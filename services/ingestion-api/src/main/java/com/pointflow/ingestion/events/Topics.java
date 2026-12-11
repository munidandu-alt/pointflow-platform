package com.pointflow.ingestion.events;

/** Topic names from contracts/events.md. Partition key for all topics: surveyId. */
public final class Topics {
    public static final String SURVEY_UPLOADED = "pointflow.survey.uploaded";
    public static final String TILE_PROCESSED = "pointflow.tile.processed";
    public static final String TILE_DLQ = "pointflow.tile.dlq";

    private Topics() {}
}
