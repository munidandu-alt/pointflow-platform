package com.pointflow.ingestion.events;

/** Ordered from least to most severe; {@code NONE} only appears as a tile's maxRiskSeverity. */
public enum RiskSeverity {
    NONE,
    LOW,
    MEDIUM,
    HIGH,
    CRITICAL;

    public static RiskSeverity max(RiskSeverity a, RiskSeverity b) {
        return a.ordinal() >= b.ordinal() ? a : b;
    }
}
