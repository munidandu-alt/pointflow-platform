CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE surveys (
    id                          UUID PRIMARY KEY,
    utility_id                  VARCHAR(64)      NOT NULL,
    corridor_name               VARCHAR(200)     NOT NULL,
    s3_bucket                   TEXT             NOT NULL,
    s3_key                      TEXT             NOT NULL,
    tile_grid_size_meters       DOUBLE PRECISION NOT NULL CHECK (tile_grid_size_meters > 0),
    clearance_threshold_meters  DOUBLE PRECISION NOT NULL CHECK (clearance_threshold_meters > 0),
    status                      VARCHAR(32)      NOT NULL,
    uploaded_event_id           UUID UNIQUE,
    uploaded_at                 TIMESTAMPTZ,
    total_tiles                 INT,
    created_at                  TIMESTAMPTZ      NOT NULL DEFAULT now(),
    updated_at                  TIMESTAMPTZ      NOT NULL DEFAULT now()
);

-- Idempotency ledger: one row per consumed eventId (at-least-once delivery => dedupe here).
CREATE TABLE processed_events (
    event_id      UUID PRIMARY KEY,
    topic         VARCHAR(255) NOT NULL,
    processed_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE tile_results (
    survey_id           UUID         NOT NULL REFERENCES surveys (id),
    tile_index          INT          NOT NULL CHECK (tile_index >= 0),
    total_tiles         INT          NOT NULL CHECK (total_tiles >= 1),
    event_id            UUID         NOT NULL,
    engine_version      VARCHAR(64)  NOT NULL,
    point_count         BIGINT       NOT NULL,
    encroachment_count  BIGINT       NOT NULL,
    max_risk_severity   VARCHAR(16)  NOT NULL,
    processed_at        TIMESTAMPTZ  NOT NULL,
    PRIMARY KEY (survey_id, tile_index)
);

-- Risk zones as PostGIS envelopes in the survey's projected CRS (SRID 0 = unspecified).
CREATE TABLE risk_zones (
    id                    BIGSERIAL PRIMARY KEY,
    survey_id             UUID             NOT NULL,
    tile_index            INT              NOT NULL,
    min_clearance_meters  DOUBLE PRECISION NOT NULL,
    classification        VARCHAR(16)      NOT NULL,
    bbox                  geometry(Polygon, 0) NOT NULL,
    FOREIGN KEY (survey_id, tile_index) REFERENCES tile_results (survey_id, tile_index) ON DELETE CASCADE
);

CREATE INDEX risk_zones_survey_idx ON risk_zones (survey_id);
CREATE INDEX risk_zones_bbox_gix ON risk_zones USING GIST (bbox);
