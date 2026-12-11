package com.pointflow.ingestion.messaging;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.pointflow.ingestion.events.SurveyUploadedEvent;
import com.pointflow.ingestion.events.Topics;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.stereotype.Component;

@Component
public class SurveyEventPublisher {

    private final KafkaTemplate<String, String> kafka;
    private final ObjectMapper mapper;

    public SurveyEventPublisher(KafkaTemplate<String, String> kafka, ObjectMapper mapper) {
        this.kafka = kafka;
        this.mapper = mapper;
    }

    /**
     * Publishes synchronously (waits for the broker ack) so a failure rolls back the caller's
     * transaction and the client can safely retry the confirm.
     */
    public void publish(SurveyUploadedEvent event) {
        try {
            String json = mapper.writeValueAsString(event);
            kafka.send(Topics.SURVEY_UPLOADED, event.surveyId().toString(), json).get(10, TimeUnit.SECONDS);
        } catch (JsonProcessingException e) {
            throw new IllegalStateException("cannot serialise " + event, e);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new EventPublishException(e);
        } catch (ExecutionException | TimeoutException e) {
            throw new EventPublishException(e);
        }
    }

    public static class EventPublishException extends RuntimeException {
        EventPublishException(Throwable cause) {
            super("failed to publish to " + Topics.SURVEY_UPLOADED, cause);
        }
    }
}
