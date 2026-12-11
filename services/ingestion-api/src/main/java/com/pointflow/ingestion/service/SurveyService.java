package com.pointflow.ingestion.service;

import com.pointflow.ingestion.domain.Survey;
import com.pointflow.ingestion.domain.SurveyStatus;
import com.pointflow.ingestion.events.RiskSeverity;
import com.pointflow.ingestion.events.SurveyUploadedEvent;
import com.pointflow.ingestion.messaging.SurveyEventPublisher;
import com.pointflow.ingestion.repository.SurveyRepository;
import com.pointflow.ingestion.repository.TileResultRepository;
import com.pointflow.ingestion.storage.ObjectStorage;
import java.time.Clock;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.UUID;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class SurveyService {

    private final SurveyRepository surveys;
    private final TileResultRepository tiles;
    private final ObjectStorage storage;
    private final SurveyEventPublisher publisher;
    private final Clock clock;

    public SurveyService(SurveyRepository surveys, TileResultRepository tiles, ObjectStorage storage,
                         SurveyEventPublisher publisher, Clock clock) {
        this.surveys = surveys;
        this.tiles = tiles;
        this.storage = storage;
        this.publisher = publisher;
        this.clock = clock;
    }

    @Transactional
    public CreatedSurvey create(String utilityId, String corridorName, double tileGridSizeMeters,
                                double clearanceThresholdMeters) {
        UUID id = UUID.randomUUID();
        String bucket = storage.defaultBucket();
        String key = "surveys/%s/%s/raw.las".formatted(utilityId, id);
        var survey = new Survey(id, utilityId, corridorName, bucket, key, tileGridSizeMeters,
                clearanceThresholdMeters, SurveyStatus.PENDING_UPLOAD, null, null, null, now());
        surveys.insert(survey);
        var upload = storage.presignPut(bucket, key);
        return new CreatedSurvey(survey, upload);
    }

    /**
     * Idempotent: the first successful call publishes pointflow.survey.uploaded; later calls return the
     * same eventId without re-publishing. The row lock serialises concurrent confirms.
     */
    @Transactional
    public Confirmation confirm(UUID id) {
        Survey s = surveys.findByIdForUpdate(id).orElseThrow(() -> new SurveyNotFoundException(id));
        if (s.uploadedEventId() != null) {
            return new Confirmation(s.id(), s.uploadedEventId(), s.status(), false);
        }
        if (!storage.exists(s.s3Bucket(), s.s3Key())) {
            throw new UploadNotFoundException(s.s3Bucket(), s.s3Key());
        }
        UUID eventId = UUID.randomUUID();
        Instant uploadedAt = now();
        surveys.markUploaded(id, eventId, uploadedAt);
        publisher.publish(new SurveyUploadedEvent(eventId, s.id(), s.utilityId(), s.corridorName(),
                s.s3Bucket(), s.s3Key(), s.tileGridSizeMeters(), s.clearanceThresholdMeters(), uploadedAt));
        return new Confirmation(s.id(), eventId, SurveyStatus.UPLOADED, true);
    }

    @Transactional(readOnly = true)
    public Report report(UUID id) {
        Survey s = surveys.findById(id).orElseThrow(() -> new SurveyNotFoundException(id));
        var totals = tiles.totals(id);
        RiskSeverity max = tiles.severities(id).stream().reduce(RiskSeverity.NONE, RiskSeverity::max);
        return new Report(s, totals, max, tiles.riskZones(id));
    }

    private Instant now() {
        return clock.instant().truncatedTo(ChronoUnit.MILLIS);
    }

    public record CreatedSurvey(Survey survey, ObjectStorage.PresignedUpload upload) {}

    public record Confirmation(UUID surveyId, UUID eventId, SurveyStatus status, boolean published) {}

    public record Report(Survey survey, TileResultRepository.Totals totals, RiskSeverity maxRiskSeverity,
                         java.util.List<TileResultRepository.StoredRiskZone> riskZones) {}
}
