package com.pointflow.ingestion.domain;

import java.time.Instant;
import java.util.UUID;

public record Survey(
        UUID id,
        String utilityId,
        String corridorName,
        String s3Bucket,
        String s3Key,
        double tileGridSizeMeters,
        double clearanceThresholdMeters,
        SurveyStatus status,
        UUID uploadedEventId,
        Instant uploadedAt,
        Integer totalTiles,
        Instant createdAt) {}
