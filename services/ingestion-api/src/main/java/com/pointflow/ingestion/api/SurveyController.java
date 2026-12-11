package com.pointflow.ingestion.api;

import com.pointflow.ingestion.api.Dtos.ConfirmSurveyResponse;
import com.pointflow.ingestion.api.Dtos.CreateSurveyRequest;
import com.pointflow.ingestion.api.Dtos.CreateSurveyResponse;
import com.pointflow.ingestion.api.Dtos.ReportRiskZone;
import com.pointflow.ingestion.api.Dtos.SurveyReport;
import com.pointflow.ingestion.service.SurveyService;
import jakarta.validation.Valid;
import java.net.URI;
import java.util.UUID;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/surveys")
public class SurveyController {

    private final SurveyService service;

    public SurveyController(SurveyService service) {
        this.service = service;
    }

    /** Registers a survey and returns a presigned PUT URL for the raw .las file. */
    @PostMapping
    public ResponseEntity<CreateSurveyResponse> create(@Valid @RequestBody CreateSurveyRequest req) {
        var created = service.create(req.utilityId(), req.corridorName(), req.tileGridSizeMeters(),
                req.clearanceThresholdMeters());
        var s = created.survey();
        var body = new CreateSurveyResponse(s.id(), s.status(), s.s3Bucket(), s.s3Key(),
                created.upload().url().toString(), "PUT", created.upload().expiresAt());
        return ResponseEntity.created(URI.create("/api/v1/surveys/" + s.id() + "/report")).body(body);
    }

    /** Confirms the upload landed and publishes pointflow.survey.uploaded (idempotent). */
    @PostMapping("/{id}/confirm")
    public ResponseEntity<ConfirmSurveyResponse> confirm(@PathVariable UUID id) {
        var c = service.confirm(id);
        return ResponseEntity.status(HttpStatus.ACCEPTED)
                .body(new ConfirmSurveyResponse(c.surveyId(), c.eventId(), c.status()));
    }

    /** Aggregated clearance report built from pointflow.tile.processed results. */
    @GetMapping("/{id}/report")
    public SurveyReport report(@PathVariable UUID id) {
        var r = service.report(id);
        var s = r.survey();
        var zones = r.riskZones().stream()
                .map(z -> new ReportRiskZone(z.tileIndex(), z.zone().minX(), z.zone().minY(), z.zone().maxX(),
                        z.zone().maxY(), z.zone().minClearanceMeters(), z.zone().classification()))
                .toList();
        return new SurveyReport(s.id(), s.utilityId(), s.corridorName(), s.status(), s.uploadedAt(),
                s.totalTiles(), r.totals().tilesProcessed(), r.totals().pointCount(),
                r.totals().encroachmentCount(), r.maxRiskSeverity(), zones);
    }
}
