package com.pointflow.ingestion.repository;

import com.pointflow.ingestion.domain.Survey;
import com.pointflow.ingestion.domain.SurveyStatus;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Timestamp;
import java.time.Instant;
import java.util.Optional;
import java.util.UUID;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.core.RowMapper;
import org.springframework.stereotype.Repository;

@Repository
public class SurveyRepository {

    private static final String COLUMNS = """
            id, utility_id, corridor_name, s3_bucket, s3_key, tile_grid_size_meters,
            clearance_threshold_meters, status, uploaded_event_id, uploaded_at, total_tiles, created_at
            """;

    private static final RowMapper<Survey> MAPPER = SurveyRepository::map;

    private final JdbcTemplate jdbc;

    public SurveyRepository(JdbcTemplate jdbc) {
        this.jdbc = jdbc;
    }

    public void insert(Survey s) {
        jdbc.update("""
                INSERT INTO surveys (id, utility_id, corridor_name, s3_bucket, s3_key,
                    tile_grid_size_meters, clearance_threshold_meters, status, created_at)
                VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
                """,
                s.id(), s.utilityId(), s.corridorName(), s.s3Bucket(), s.s3Key(),
                s.tileGridSizeMeters(), s.clearanceThresholdMeters(), s.status().name(),
                Timestamp.from(s.createdAt()));
    }

    public Optional<Survey> findById(UUID id) {
        return jdbc.query("SELECT " + COLUMNS + " FROM surveys WHERE id = ?", MAPPER, id).stream().findFirst();
    }

    /** Row-locks the survey for the rest of the transaction (serialises concurrent confirms / tile results). */
    public Optional<Survey> findByIdForUpdate(UUID id) {
        return jdbc.query("SELECT " + COLUMNS + " FROM surveys WHERE id = ? FOR UPDATE", MAPPER, id)
                .stream().findFirst();
    }

    public void markUploaded(UUID id, UUID eventId, Instant uploadedAt) {
        jdbc.update("""
                UPDATE surveys SET status = ?, uploaded_event_id = ?, uploaded_at = ?, updated_at = now()
                WHERE id = ?
                """, SurveyStatus.UPLOADED.name(), eventId, Timestamp.from(uploadedAt), id);
    }

    public void updateProgress(UUID id, SurveyStatus status, int totalTiles) {
        jdbc.update("UPDATE surveys SET status = ?, total_tiles = ?, updated_at = now() WHERE id = ?",
                status.name(), totalTiles, id);
    }

    private static Survey map(ResultSet rs, int row) throws SQLException {
        Timestamp uploadedAt = rs.getTimestamp("uploaded_at");
        return new Survey(
                rs.getObject("id", UUID.class),
                rs.getString("utility_id"),
                rs.getString("corridor_name"),
                rs.getString("s3_bucket"),
                rs.getString("s3_key"),
                rs.getDouble("tile_grid_size_meters"),
                rs.getDouble("clearance_threshold_meters"),
                SurveyStatus.valueOf(rs.getString("status")),
                rs.getObject("uploaded_event_id", UUID.class),
                uploadedAt == null ? null : uploadedAt.toInstant(),
                (Integer) rs.getObject("total_tiles"),
                rs.getTimestamp("created_at").toInstant());
    }
}
