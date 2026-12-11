package com.pointflow.ingestion.service;

import com.pointflow.ingestion.domain.Survey;
import com.pointflow.ingestion.domain.SurveyStatus;
import com.pointflow.ingestion.events.TileProcessedEvent;
import com.pointflow.ingestion.events.Topics;
import com.pointflow.ingestion.repository.ProcessedEventRepository;
import com.pointflow.ingestion.repository.SurveyRepository;
import com.pointflow.ingestion.repository.TileResultRepository;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class TileResultService {

    private static final Logger log = LoggerFactory.getLogger(TileResultService.class);

    private final ProcessedEventRepository processedEvents;
    private final SurveyRepository surveys;
    private final TileResultRepository tiles;

    public TileResultService(ProcessedEventRepository processedEvents, SurveyRepository surveys,
                             TileResultRepository tiles) {
        this.processedEvents = processedEvents;
        this.surveys = surveys;
        this.tiles = tiles;
    }

    /**
     * Applies one tile result exactly once: the eventId ledger insert, the tile upsert and the survey
     * progress update commit (or roll back) together.
     *
     * @return {@code false} if the event was a duplicate and was skipped
     */
    @Transactional
    public boolean apply(TileProcessedEvent e) {
        Survey survey = surveys.findByIdForUpdate(e.surveyId())
                .orElseThrow(() -> new UnknownSurveyException(e.surveyId()));
        if (!processedEvents.markProcessed(e.eventId(), Topics.TILE_PROCESSED)) {
            log.info("skipping duplicate event {} (survey {}, tile {})", e.eventId(), e.surveyId(), e.tileIndex());
            return false;
        }
        tiles.upsert(e);
        int done = tiles.countTiles(e.surveyId());
        SurveyStatus status = done >= e.totalTiles() ? SurveyStatus.COMPLETE : SurveyStatus.PROCESSING;
        surveys.updateProgress(survey.id(), status, e.totalTiles());
        log.info("survey {} tile {}/{} applied -> {}", e.surveyId(), done, e.totalTiles(), status);
        return true;
    }
}
