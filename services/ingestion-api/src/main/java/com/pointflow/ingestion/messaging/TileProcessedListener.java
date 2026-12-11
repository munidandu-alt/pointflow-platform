package com.pointflow.ingestion.messaging;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.pointflow.ingestion.events.TileProcessedEvent;
import com.pointflow.ingestion.events.Topics;
import com.pointflow.ingestion.service.TileResultService;
import org.apache.kafka.clients.consumer.ConsumerRecord;
import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.stereotype.Component;

/**
 * Consumes pointflow.tile.processed. Offsets are committed per record after the DB transaction
 * succeeds (ack-mode: record); failures are retried then dead-lettered by KafkaConfig's error handler.
 */
@Component
public class TileProcessedListener {

    private final ObjectMapper mapper;
    private final TileResultService tileResults;

    public TileProcessedListener(ObjectMapper mapper, TileResultService tileResults) {
        this.mapper = mapper;
        this.tileResults = tileResults;
    }

    @KafkaListener(topics = Topics.TILE_PROCESSED, groupId = "${spring.kafka.consumer.group-id:ingestion-api}")
    public void onTileProcessed(ConsumerRecord<String, String> record) throws JsonProcessingException {
        TileProcessedEvent event = mapper.readValue(record.value(), TileProcessedEvent.class);
        event.validate();
        tileResults.apply(event);
    }
}
