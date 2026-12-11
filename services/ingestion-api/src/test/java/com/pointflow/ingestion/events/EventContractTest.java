package com.pointflow.ingestion.events;

import static org.assertj.core.api.Assertions.assertThat;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import java.time.Instant;
import java.util.List;
import java.util.Set;
import java.util.UUID;
import java.util.stream.Collectors;
import java.util.stream.StreamSupport;
import org.junit.jupiter.api.Test;
import org.springframework.http.converter.json.Jackson2ObjectMapperBuilder;

/** Guards the JSON shape against contracts/events.md (field names are the contract). */
class EventContractTest {

    private final ObjectMapper mapper = Jackson2ObjectMapperBuilder.json().build();

    @Test
    void surveyUploadedHasExactlyTheContractFields() throws Exception {
        var event = new SurveyUploadedEvent(UUID.randomUUID(), UUID.randomUUID(), "ausnet", "Kinglake 66kV",
                "pointflow-raw", "surveys/ausnet/x/raw.las", 50.0, 3.0, Instant.parse("2026-12-11T08:30:00Z"));

        JsonNode json = mapper.readTree(mapper.writeValueAsString(event));

        assertThat(fieldNames(json)).containsExactlyInAnyOrder(
                "eventId", "surveyId", "utilityId", "corridorName", "s3Bucket", "s3Key",
                "tileGridSizeMeters", "clearanceThresholdMeters", "uploadedAt");
        assertThat(json.get("uploadedAt").asText()).isEqualTo("2026-12-11T08:30:00Z");
        assertThat(json.get("tileGridSizeMeters").isNumber()).isTrue();
    }

    @Test
    void tileProcessedRoundTripsTheContractExample() throws Exception {
        String example = """
                {
                  "eventId": "9c3e5c1a-1d2b-4e6f-8a9b-0c1d2e3f4a5b",
                  "surveyId": "6f1c2b0e-8a7d-4f8b-9a51-3d2e1c0b9f87",
                  "tileIndex": 4,
                  "totalTiles": 12,
                  "engineVersion": "tile-worker/0.1.0",
                  "pointCount": 182344,
                  "encroachmentCount": 37,
                  "maxRiskSeverity": "HIGH",
                  "riskZones": [
                    { "minX": 321050.2, "minY": 5823110.7, "maxX": 321058.9, "maxY": 5823117.3,
                      "minClearanceMeters": 1.12, "classification": "HIGH" }
                  ],
                  "processedAt": "2026-12-11T08:31:12Z",
                  "someFutureField": "ignored"
                }
                """;

        TileProcessedEvent e = mapper.readValue(example, TileProcessedEvent.class);
        e.validate();

        assertThat(e.tileIndex()).isEqualTo(4);
        assertThat(e.maxRiskSeverity()).isEqualTo(RiskSeverity.HIGH);
        assertThat(e.riskZones()).containsExactly(
                new RiskZone(321050.2, 5823110.7, 321058.9, 5823117.3, 1.12, RiskSeverity.HIGH));

        JsonNode back = mapper.readTree(mapper.writeValueAsString(e));
        assertThat(fieldNames(back)).containsExactlyInAnyOrder(
                "eventId", "surveyId", "tileIndex", "totalTiles", "engineVersion", "pointCount",
                "encroachmentCount", "maxRiskSeverity", "riskZones", "processedAt");
        assertThat(fieldNames(back.get("riskZones").get(0))).containsExactlyInAnyOrder(
                "minX", "minY", "maxX", "maxY", "minClearanceMeters", "classification");
    }

    @Test
    void severityOrdering() {
        assertThat(RiskSeverity.max(RiskSeverity.LOW, RiskSeverity.CRITICAL)).isEqualTo(RiskSeverity.CRITICAL);
        assertThat(List.of(RiskSeverity.values())).containsExactly(
                RiskSeverity.NONE, RiskSeverity.LOW, RiskSeverity.MEDIUM, RiskSeverity.HIGH, RiskSeverity.CRITICAL);
    }

    private static Set<String> fieldNames(JsonNode node) {
        return StreamSupport.stream(((Iterable<String>) node::fieldNames).spliterator(), false)
                .collect(Collectors.toSet());
    }
}
