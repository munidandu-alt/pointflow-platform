package com.pointflow.ingestion.messaging;

import com.pointflow.ingestion.events.Topics;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.concurrent.TimeUnit;
import org.apache.kafka.clients.consumer.ConsumerRecord;
import org.apache.kafka.clients.producer.ProducerRecord;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.stereotype.Component;

/** Routes a failed record to pointflow.tile.dlq: original key/value + dlq.* headers (contracts/events.md). */
@Component
public class DlqPublisher {

    private static final Logger log = LoggerFactory.getLogger(DlqPublisher.class);
    private static final int MAX_ERROR_BYTES = 1024;

    private final KafkaTemplate<String, String> kafka;

    public DlqPublisher(KafkaTemplate<String, String> kafka) {
        this.kafka = kafka;
    }

    public void publish(ConsumerRecord<?, ?> record, Exception ex, int attempts) {
        var out = new ProducerRecord<String, String>(
                Topics.TILE_DLQ, null,
                record.key() == null ? null : record.key().toString(),
                record.value() == null ? null : record.value().toString());
        header(out, "dlq.original.topic", record.topic());
        header(out, "dlq.original.partition", Integer.toString(record.partition()));
        header(out, "dlq.original.offset", Long.toString(record.offset()));
        header(out, "dlq.consumer", "ingestion-api");
        header(out, "dlq.error", truncate(rootMessage(ex)));
        header(out, "dlq.attempts", Integer.toString(attempts));
        header(out, "dlq.failed.at", Instant.now().truncatedTo(ChronoUnit.MILLIS).toString());
        try {
            kafka.send(out).get(10, TimeUnit.SECONDS);
            log.warn("dead-lettered {}-{}@{}: {}", record.topic(), record.partition(), record.offset(), rootMessage(ex));
        } catch (Exception e) {
            // Throwing makes the error handler retry the recovery instead of skipping the record.
            throw new IllegalStateException("failed to publish to " + Topics.TILE_DLQ, e);
        }
    }

    private static void header(ProducerRecord<String, String> r, String name, String value) {
        r.headers().add(name, value.getBytes(StandardCharsets.UTF_8));
    }

    private static String rootMessage(Throwable t) {
        Throwable root = t;
        while (root.getCause() != null && root.getCause() != root) {
            root = root.getCause();
        }
        return root.getClass().getSimpleName() + ": " + root.getMessage();
    }

    private static String truncate(String s) {
        byte[] bytes = s.getBytes(StandardCharsets.UTF_8);
        return bytes.length <= MAX_ERROR_BYTES ? s : new String(bytes, 0, MAX_ERROR_BYTES, StandardCharsets.UTF_8);
    }
}
