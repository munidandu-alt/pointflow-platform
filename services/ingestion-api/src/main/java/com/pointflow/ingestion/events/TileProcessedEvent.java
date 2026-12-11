package com.pointflow.ingestion.events;

import com.fasterxml.jackson.annotation.JsonFormat;
import java.time.Instant;
import java.util.List;
import java.util.UUID;

/** contracts/events.md -> pointflow.tile.processed. Field names are part of the contract. */
public record TileProcessedEvent(
        UUID eventId,
        UUID surveyId,
        int tileIndex,
        int totalTiles,
        String engineVersion,
        long pointCount,
        long encroachmentCount,
        RiskSeverity maxRiskSeverity,
        List<RiskZone> riskZones,
        @JsonFormat(shape = JsonFormat.Shape.STRING) Instant processedAt) {

    /** Rejects payloads that violate the contract's invariants (not retryable). */
    public void validate() {
        if (eventId == null || surveyId == null) {
            throw new IllegalArgumentException("eventId and surveyId are required");
        }
        if (totalTiles < 1 || tileIndex < 0 || tileIndex >= totalTiles) {
            throw new IllegalArgumentException(
                    "invalid tileIndex/totalTiles: " + tileIndex + "/" + totalTiles);
        }
        if (maxRiskSeverity == null || engineVersion == null || processedAt == null) {
            throw new IllegalArgumentException("maxRiskSeverity, engineVersion and processedAt are required");
        }
        if (pointCount < 0 || encroachmentCount < 0) {
            throw new IllegalArgumentException("counts must be >= 0");
        }
    }
}
