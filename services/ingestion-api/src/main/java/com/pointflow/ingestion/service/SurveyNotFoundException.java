package com.pointflow.ingestion.service;

import java.util.UUID;

public class SurveyNotFoundException extends RuntimeException {
    public SurveyNotFoundException(UUID id) {
        super("survey " + id + " not found");
    }
}
