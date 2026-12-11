package com.pointflow.ingestion.repository;

import com.pointflow.ingestion.events.RiskSeverity;
import com.pointflow.ingestion.events.RiskZone;
import com.pointflow.ingestion.events.TileProcessedEvent;
import java.sql.Timestamp;
import java.util.List;
import java.util.UUID;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Repository;

@Repository
public class TileResultRepository {

    private final JdbcTemplate jdbc;

    public TileResultRepository(JdbcTemplate jdbc) {
        this.jdbc = jdbc;
    }

    /** Inserts or replaces the result for (surveyId, tileIndex), including its risk zones. */
    public void upsert(TileProcessedEvent e) {
        jdbc.update("""
                INSERT INTO tile_results (survey_id, tile_index, total_tiles, event_id, engine_version,
                    point_count, encroachment_count, max_risk_severity, processed_at)
                VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
                ON CONFLICT (survey_id, tile_index) DO UPDATE SET
                    total_tiles = EXCLUDED.total_tiles,
                    event_id = EXCLUDED.event_id,
                    engine_version = EXCLUDED.engine_version,
                    point_count = EXCLUDED.point_count,
                    encroachment_count = EXCLUDED.encroachment_count,
                    max_risk_severity = EXCLUDED.max_risk_severity,
                    processed_at = EXCLUDED.processed_at
                """,
                e.surveyId(), e.tileIndex(), e.totalTiles(), e.eventId(), e.engineVersion(),
                e.pointCount(), e.encroachmentCount(), e.maxRiskSeverity().name(),
                Timestamp.from(e.processedAt()));

        jdbc.update("DELETE FROM risk_zones WHERE survey_id = ? AND tile_index = ?", e.surveyId(), e.tileIndex());
        List<RiskZone> zones = e.riskZones() == null ? List.of() : e.riskZones();
        jdbc.batchUpdate("""
                INSERT INTO risk_zones (survey_id, tile_index, min_clearance_meters, classification, bbox)
                VALUES (?, ?, ?, ?, ST_MakeEnvelope(?, ?, ?, ?, 0))
                """,
                zones.stream().map(z -> new Object[] {
                        e.surveyId(), e.tileIndex(), z.minClearanceMeters(), z.classification().name(),
                        z.minX(), z.minY(), z.maxX(), z.maxY()
                }).toList());
    }

    public int countTiles(UUID surveyId) {
        Integer n = jdbc.queryForObject("SELECT count(*) FROM tile_results WHERE survey_id = ?", Integer.class, surveyId);
        return n == null ? 0 : n;
    }

    public Totals totals(UUID surveyId) {
        return jdbc.queryForObject("""
                SELECT count(*) AS tiles,
                       coalesce(sum(point_count), 0) AS points,
                       coalesce(sum(encroachment_count), 0) AS encroachments
                FROM tile_results WHERE survey_id = ?
                """,
                (rs, i) -> new Totals(rs.getInt("tiles"), rs.getLong("points"), rs.getLong("encroachments")),
                surveyId);
    }

    public List<RiskSeverity> severities(UUID surveyId) {
        return jdbc.query("SELECT DISTINCT max_risk_severity FROM tile_results WHERE survey_id = ?",
                (rs, i) -> RiskSeverity.valueOf(rs.getString(1)), surveyId);
    }

    public List<StoredRiskZone> riskZones(UUID surveyId) {
        return jdbc.query("""
                SELECT tile_index, ST_XMin(bbox) AS min_x, ST_YMin(bbox) AS min_y,
                       ST_XMax(bbox) AS max_x, ST_YMax(bbox) AS max_y,
                       min_clearance_meters, classification
                FROM risk_zones WHERE survey_id = ?
                ORDER BY min_clearance_meters ASC, tile_index ASC
                """,
                (rs, i) -> new StoredRiskZone(
                        rs.getInt("tile_index"),
                        new RiskZone(rs.getDouble("min_x"), rs.getDouble("min_y"), rs.getDouble("max_x"),
                                rs.getDouble("max_y"), rs.getDouble("min_clearance_meters"),
                                RiskSeverity.valueOf(rs.getString("classification")))),
                surveyId);
    }

    public record Totals(int tilesProcessed, long pointCount, long encroachmentCount) {}

    public record StoredRiskZone(int tileIndex, RiskZone zone) {}
}
