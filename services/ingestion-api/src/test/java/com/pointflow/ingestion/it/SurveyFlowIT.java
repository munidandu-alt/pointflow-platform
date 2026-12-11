package com.pointflow.ingestion.it;

import static org.assertj.core.api.Assertions.assertThat;
import static org.awaitility.Awaitility.await;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.pointflow.ingestion.events.RiskSeverity;
import com.pointflow.ingestion.events.RiskZone;
import com.pointflow.ingestion.events.TileProcessedEvent;
import com.pointflow.ingestion.events.Topics;
import com.pointflow.ingestion.repository.ProcessedEventRepository;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.Properties;
import java.util.UUID;
import org.apache.kafka.clients.consumer.ConsumerConfig;
import org.apache.kafka.clients.consumer.ConsumerRecord;
import org.apache.kafka.clients.consumer.KafkaConsumer;
import org.apache.kafka.common.header.Header;
import org.apache.kafka.common.serialization.StringDeserializer;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.web.client.TestRestTemplate;
import org.springframework.http.HttpStatus;
import org.springframework.kafka.core.KafkaTemplate;
import software.amazon.awssdk.services.s3.S3Client;
import software.amazon.awssdk.services.s3.model.CreateBucketRequest;
import software.amazon.awssdk.services.s3.model.HeadBucketRequest;
import software.amazon.awssdk.services.s3.model.NoSuchBucketException;

class SurveyFlowIT extends AbstractContainersIT {

    @Autowired TestRestTemplate http;
    @Autowired KafkaTemplate<String, String> kafka;
    @Autowired ObjectMapper mapper;
    @Autowired S3Client s3;
    @Autowired ProcessedEventRepository processedEvents;

    private final HttpClient raw = HttpClient.newHttpClient();

    @BeforeEach
    void bucket() {
        try {
            s3.headBucket(HeadBucketRequest.builder().bucket(BUCKET).build());
        } catch (NoSuchBucketException e) {
            s3.createBucket(CreateBucketRequest.builder().bucket(BUCKET).build());
        }
    }

    @Test
    void createUploadConfirmPublishesSurveyUploadedEvent() throws Exception {
        JsonNode created = createSurvey("ausnet", 25.0, 3.0);
        String surveyId = created.get("surveyId").asText();
        assertThat(created.get("status").asText()).isEqualTo("PENDING_UPLOAD");
        assertThat(created.get("s3Key").asText()).isEqualTo("surveys/ausnet/" + surveyId + "/raw.las");

        int put = upload(created.get("uploadUrl").asText(), "fake-las-bytes");
        assertThat(put).isEqualTo(200);

        var confirm = http.postForEntity("/api/v1/surveys/{id}/confirm", null, JsonNode.class, surveyId);
        assertThat(confirm.getStatusCode()).isEqualTo(HttpStatus.ACCEPTED);
        String eventId = confirm.getBody().get("eventId").asText();

        ConsumerRecord<String, String> rec = awaitRecord(Topics.SURVEY_UPLOADED, surveyId);
        assertThat(rec.key()).isEqualTo(surveyId);
        JsonNode evt = mapper.readTree(rec.value());
        assertThat(evt.get("eventId").asText()).isEqualTo(eventId);
        assertThat(evt.get("surveyId").asText()).isEqualTo(surveyId);
        assertThat(evt.get("utilityId").asText()).isEqualTo("ausnet");
        assertThat(evt.get("corridorName").asText()).isEqualTo("IT corridor");
        assertThat(evt.get("s3Bucket").asText()).isEqualTo(BUCKET);
        assertThat(evt.get("s3Key").asText()).isEqualTo(created.get("s3Key").asText());
        assertThat(evt.get("tileGridSizeMeters").asDouble()).isEqualTo(25.0);
        assertThat(evt.get("clearanceThresholdMeters").asDouble()).isEqualTo(3.0);
        assertThat(Instant.parse(evt.get("uploadedAt").asText())).isBefore(Instant.now().plusSeconds(1));
    }

    @Test
    void confirmIsIdempotentAndPublishesOnce() throws Exception {
        JsonNode created = createSurvey("idem", 50.0, 3.0);
        String surveyId = created.get("surveyId").asText();
        upload(created.get("uploadUrl").asText(), "x");

        String first = http.postForEntity("/api/v1/surveys/{id}/confirm", null, JsonNode.class, surveyId)
                .getBody().get("eventId").asText();
        String second = http.postForEntity("/api/v1/surveys/{id}/confirm", null, JsonNode.class, surveyId)
                .getBody().get("eventId").asText();
        assertThat(second).isEqualTo(first);

        List<ConsumerRecord<String, String>> all = drain(Topics.SURVEY_UPLOADED, Duration.ofSeconds(5));
        assertThat(all.stream().filter(r -> surveyId.equals(r.key()))).hasSize(1);
    }

    @Test
    void confirmWithoutUploadIsConflict() {
        String surveyId = createSurvey("noupload", 50.0, 3.0).get("surveyId").asText();
        var resp = http.postForEntity("/api/v1/surveys/{id}/confirm", null, JsonNode.class, surveyId);
        assertThat(resp.getStatusCode()).isEqualTo(HttpStatus.CONFLICT);
    }

    @Test
    void unknownSurveyIs404AndInvalidRequestIs400() {
        assertThat(http.getForEntity("/api/v1/surveys/{id}/report", String.class, UUID.randomUUID())
                .getStatusCode()).isEqualTo(HttpStatus.NOT_FOUND);
        var bad = http.postForEntity("/api/v1/surveys",
                Map.of("utilityId", "", "corridorName", "x", "tileGridSizeMeters", -1), String.class);
        assertThat(bad.getStatusCode()).isEqualTo(HttpStatus.BAD_REQUEST);
    }

    @Test
    void tileResultsAreAggregatedIdempotentlyIntoTheReport() throws Exception {
        JsonNode created = createSurvey("report", 50.0, 3.0);
        UUID surveyId = UUID.fromString(created.get("surveyId").asText());
        upload(created.get("uploadUrl").asText(), "x");
        http.postForEntity("/api/v1/surveys/{id}/confirm", null, JsonNode.class, surveyId);

        var tile0 = tile(surveyId, 0, 2, 1000, 3, RiskSeverity.HIGH,
                List.of(new RiskZone(10, 20, 15, 25, 1.2, RiskSeverity.HIGH)));
        var tile1 = tile(surveyId, 1, 2, 500, 0, RiskSeverity.NONE, List.of());

        send(tile0);
        send(tile0); // redelivery: same eventId must not double-count
        send(tile1);

        await().atMost(Duration.ofSeconds(30)).untilAsserted(() -> {
            JsonNode report = http.getForObject("/api/v1/surveys/{id}/report", JsonNode.class, surveyId);
            assertThat(report.get("status").asText()).isEqualTo("COMPLETE");
        });

        JsonNode report = http.getForObject("/api/v1/surveys/{id}/report", JsonNode.class, surveyId);
        assertThat(report.get("totalTiles").asInt()).isEqualTo(2);
        assertThat(report.get("tilesProcessed").asInt()).isEqualTo(2);
        assertThat(report.get("pointCount").asLong()).isEqualTo(1500);
        assertThat(report.get("encroachmentCount").asLong()).isEqualTo(3);
        assertThat(report.get("maxRiskSeverity").asText()).isEqualTo("HIGH");
        assertThat(report.get("riskZones")).hasSize(1);
        JsonNode zone = report.get("riskZones").get(0);
        assertThat(zone.get("minX").asDouble()).isEqualTo(10.0);
        assertThat(zone.get("maxY").asDouble()).isEqualTo(25.0);
        assertThat(zone.get("minClearanceMeters").asDouble()).isEqualTo(1.2);
        assertThat(zone.get("classification").asText()).isEqualTo("HIGH");
        assertThat(processedEvents.exists(tile0.eventId())).isTrue();
    }

    @Test
    void undecodableTileEventIsDeadLettered() throws Exception {
        String key = UUID.randomUUID().toString();
        kafka.send(Topics.TILE_PROCESSED, key, "{not json").get();

        ConsumerRecord<String, String> dlq = awaitRecord(Topics.TILE_DLQ, key);
        assertThat(dlq.value()).isEqualTo("{not json");
        assertThat(header(dlq, "dlq.original.topic")).isEqualTo(Topics.TILE_PROCESSED);
        assertThat(header(dlq, "dlq.consumer")).isEqualTo("ingestion-api");
        assertThat(header(dlq, "dlq.error")).isNotBlank();
        assertThat(header(dlq, "dlq.attempts")).isEqualTo("1"); // poison message: not retried
        assertThat(header(dlq, "dlq.failed.at")).isNotBlank();
    }

    // ---------- helpers ----------

    private JsonNode createSurvey(String utility, double grid, double threshold) {
        var resp = http.postForEntity("/api/v1/surveys", Map.of(
                "utilityId", utility, "corridorName", "IT corridor",
                "tileGridSizeMeters", grid, "clearanceThresholdMeters", threshold), JsonNode.class);
        assertThat(resp.getStatusCode()).isEqualTo(HttpStatus.CREATED);
        return resp.getBody();
    }

    private int upload(String url, String body) throws Exception {
        var req = HttpRequest.newBuilder(URI.create(url))
                .PUT(HttpRequest.BodyPublishers.ofString(body)).build();
        return raw.send(req, HttpResponse.BodyHandlers.discarding()).statusCode();
    }

    private TileProcessedEvent tile(UUID surveyId, int idx, int total, long points, long enc,
                                    RiskSeverity sev, List<RiskZone> zones) {
        return new TileProcessedEvent(UUID.randomUUID(), surveyId, idx, total, "tile-worker/test",
                points, enc, sev, zones, Instant.now());
    }

    private void send(TileProcessedEvent e) throws Exception {
        kafka.send(Topics.TILE_PROCESSED, e.surveyId().toString(), mapper.writeValueAsString(e)).get();
    }

    private ConsumerRecord<String, String> awaitRecord(String topic, String key) {
        try (KafkaConsumer<String, String> c = consumer()) {
            c.subscribe(List.of(topic));
            long deadline = System.nanoTime() + Duration.ofSeconds(30).toNanos();
            while (System.nanoTime() < deadline) {
                for (var r : c.poll(Duration.ofMillis(500))) {
                    if (key.equals(r.key())) {
                        return r;
                    }
                }
            }
        }
        throw new AssertionError("no record with key " + key + " on " + topic);
    }

    private List<ConsumerRecord<String, String>> drain(String topic, Duration window) {
        List<ConsumerRecord<String, String>> out = new ArrayList<>();
        try (KafkaConsumer<String, String> c = consumer()) {
            c.subscribe(List.of(topic));
            long deadline = System.nanoTime() + window.toNanos();
            while (System.nanoTime() < deadline) {
                c.poll(Duration.ofMillis(500)).forEach(out::add);
            }
        }
        return out;
    }

    private static KafkaConsumer<String, String> consumer() {
        var p = new Properties();
        p.put(ConsumerConfig.BOOTSTRAP_SERVERS_CONFIG, KAFKA.getBootstrapServers());
        p.put(ConsumerConfig.GROUP_ID_CONFIG, "it-" + UUID.randomUUID());
        p.put(ConsumerConfig.AUTO_OFFSET_RESET_CONFIG, "earliest");
        p.put(ConsumerConfig.KEY_DESERIALIZER_CLASS_CONFIG, StringDeserializer.class);
        p.put(ConsumerConfig.VALUE_DESERIALIZER_CLASS_CONFIG, StringDeserializer.class);
        return new KafkaConsumer<>(p);
    }

    private static String header(ConsumerRecord<?, ?> r, String name) {
        Header h = r.headers().lastHeader(name);
        return h == null ? null : new String(h.value(), StandardCharsets.UTF_8);
    }
}
