package com.pointflow.ingestion.domain;

public enum SurveyStatus {
    /** Created, waiting for the client to PUT the .las file to the presigned URL. */
    PENDING_UPLOAD,
    /** Upload confirmed, pointflow.survey.uploaded published. */
    UPLOADED,
    /** At least one tile result received. */
    PROCESSING,
    /** All {@code totalTiles} tile results received. */
    COMPLETE
}
