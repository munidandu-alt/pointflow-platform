package com.pointflow.ingestion.api;

import com.pointflow.ingestion.domain.SurveyStatus;
import com.pointflow.ingestion.events.RiskSeverity;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Positive;
import jakarta.validation.constraints.Size;
import java.time.Instant;
import java.util.List;
import java.util.UUID;

/** REST request/response bodies for /api/v1/surveys. */
public final class Dtos {

    private Dtos() {}

    public record CreateSurveyRequest(
            @NotBlank @Size(max = 64) @Pattern(regexp = "[A-Za-z0-9._-]+",
                    message = "may only contain letters, digits, '.', '_' and '-'") String utilityId,
            @NotBlank @Size(max = 200) String corridorName,
            @NotNull @Positive Double tileGridSizeMeters,
            @NotNull @Positive Double clearanceThresholdMeters) {}

    public record CreateSurveyResponse(
            UUID surveyId,
            SurveyStatus status,
            String s3Bucket,
            String s3Key,
            String uploadUrl,
            String uploadMethod,
            Instant uploadUrlExpiresAt) {}

    public record ConfirmSurveyResponse(UUID surveyId, UUID eventId, SurveyStatus status) {}

    public record ReportRiskZone(
            int tileIndex,
            double minX,
            double minY,
            double maxX,
            double maxY,
            double minClearanceMeters,
            RiskSeverity classification) {}

    public record SurveyReport(
            UUID surveyId,
            String utilityId,
            String corridorName,
            SurveyStatus status,
            Instant uploadedAt,
            Integer totalTiles,
            int tilesProcessed,
            long pointCount,
            long encroachmentCount,
            RiskSeverity maxRiskSeverity,
            List<ReportRiskZone> riskZones) {}
}
