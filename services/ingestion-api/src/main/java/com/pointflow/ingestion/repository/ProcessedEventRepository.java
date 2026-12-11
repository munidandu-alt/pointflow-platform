package com.pointflow.ingestion.repository;

import java.util.UUID;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Repository;

/** Idempotency ledger for consumed events (contracts/events.md: consumers MUST dedupe on eventId). */
@Repository
public class ProcessedEventRepository {

    private final JdbcTemplate jdbc;

    public ProcessedEventRepository(JdbcTemplate jdbc) {
        this.jdbc = jdbc;
    }

    /**
     * Records the event as processed. Must run in the same transaction as the event's side effects.
     *
     * @return {@code true} if this is the first time we see {@code eventId}, {@code false} for a duplicate
     */
    public boolean markProcessed(UUID eventId, String topic) {
        int inserted = jdbc.update(
                "INSERT INTO processed_events (event_id, topic) VALUES (?, ?) ON CONFLICT (event_id) DO NOTHING",
                eventId, topic);
        return inserted == 1;
    }

    public boolean exists(UUID eventId) {
        Integer n = jdbc.queryForObject("SELECT count(*) FROM processed_events WHERE event_id = ?", Integer.class, eventId);
        return n != null && n > 0;
    }
}
