package com.pointflow.ingestion.config;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.pointflow.ingestion.events.Topics;
import com.pointflow.ingestion.messaging.DlqPublisher;
import com.pointflow.ingestion.service.UnknownSurveyException;
import java.util.List;
import org.apache.kafka.clients.admin.NewTopic;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.kafka.config.TopicBuilder;
import org.springframework.kafka.listener.DefaultErrorHandler;
import org.springframework.util.backoff.FixedBackOff;

@Configuration
public class KafkaConfig {

    /** Total delivery attempts before a record is dead-lettered (1 + 2 retries). */
    static final int MAX_ATTEMPTS = 3;

    @Bean
    NewTopic surveyUploadedTopic() {
        return TopicBuilder.name(Topics.SURVEY_UPLOADED).partitions(3).replicas(1).build();
    }

    @Bean
    NewTopic tileProcessedTopic() {
        return TopicBuilder.name(Topics.TILE_PROCESSED).partitions(3).replicas(1).build();
    }

    @Bean
    NewTopic tileDlqTopic() {
        return TopicBuilder.name(Topics.TILE_DLQ).partitions(1).replicas(1).build();
    }

    /**
     * Picked up by Spring Boot's listener container factory. Retries transient failures, then routes
     * the original record to {@code pointflow.tile.dlq} with the headers defined in contracts/events.md.
     */
    @Bean
    DefaultErrorHandler kafkaErrorHandler(DlqPublisher dlqPublisher) {
        var handler = new DefaultErrorHandler(
                (record, ex) -> dlqPublisher.publish(record, ex, isNotRetryable(ex) ? 1 : MAX_ATTEMPTS),
                new FixedBackOff(500L, MAX_ATTEMPTS - 1));
        handler.addNotRetryableExceptions(NOT_RETRYABLE.toArray(Class[]::new));
        return handler;
    }

    /** Poison messages: retrying cannot help, dead-letter on the first failure. */
    private static final List<Class<? extends Exception>> NOT_RETRYABLE = List.of(
            JsonProcessingException.class, IllegalArgumentException.class, UnknownSurveyException.class);

    static boolean isNotRetryable(Throwable ex) {
        for (Throwable t = ex; t != null; t = t.getCause() == t ? null : t.getCause()) {
            for (var type : NOT_RETRYABLE) {
                if (type.isInstance(t)) {
                    return true;
                }
            }
        }
        return false;
    }
}
