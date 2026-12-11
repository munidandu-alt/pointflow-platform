package com.pointflow.ingestion.service;

import java.util.UUID;

/** A consumed event references a survey we don't know about (not retryable -> DLQ). */
public class UnknownSurveyException extends RuntimeException {
    public UnknownSurveyException(UUID id) {
        super("event references unknown survey " + id);
    }
}
