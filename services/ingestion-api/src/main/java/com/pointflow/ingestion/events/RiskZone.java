package com.pointflow.ingestion.events;

/** contracts/events.md -> RiskZone. */
public record RiskZone(
        double minX,
        double minY,
        double maxX,
        double maxY,
        double minClearanceMeters,
        RiskSeverity classification) {}
