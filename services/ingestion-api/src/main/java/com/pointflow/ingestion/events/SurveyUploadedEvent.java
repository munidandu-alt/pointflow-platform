package com.pointflow.ingestion.events;

import com.fasterxml.jackson.annotation.JsonFormat;
import java.time.Instant;
import java.util.UUID;

/** contracts/events.md -> pointflow.survey.uploaded. Field names are part of the contract. */
public record SurveyUploadedEvent(
        UUID eventId,
        UUID surveyId,
        String utilityId,
        String corridorName,
        String s3Bucket,
        String s3Key,
        double tileGridSizeMeters,
        double clearanceThresholdMeters,
        @JsonFormat(shape = JsonFormat.Shape.STRING) Instant uploadedAt) {}
