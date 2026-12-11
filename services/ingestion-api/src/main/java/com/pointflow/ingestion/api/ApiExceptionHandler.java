package com.pointflow.ingestion.api;

import com.pointflow.ingestion.messaging.SurveyEventPublisher.EventPublishException;
import com.pointflow.ingestion.service.SurveyNotFoundException;
import com.pointflow.ingestion.service.UploadNotFoundException;
import org.springframework.http.HttpStatus;
import org.springframework.http.ProblemDetail;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.servlet.mvc.method.annotation.ResponseEntityExceptionHandler;

@RestControllerAdvice
public class ApiExceptionHandler extends ResponseEntityExceptionHandler {

    @ExceptionHandler(SurveyNotFoundException.class)
    ProblemDetail notFound(SurveyNotFoundException e) {
        return problem(HttpStatus.NOT_FOUND, "Survey not found", e.getMessage());
    }

    @ExceptionHandler(UploadNotFoundException.class)
    ProblemDetail uploadMissing(UploadNotFoundException e) {
        return problem(HttpStatus.CONFLICT, "Upload not found", e.getMessage());
    }

    @ExceptionHandler(EventPublishException.class)
    ProblemDetail publishFailed(EventPublishException e) {
        return problem(HttpStatus.SERVICE_UNAVAILABLE, "Event bus unavailable",
                "Could not publish the upload event; the confirm was rolled back and can be retried.");
    }

    private static ProblemDetail problem(HttpStatus status, String title, String detail) {
        ProblemDetail pd = ProblemDetail.forStatusAndDetail(status, detail);
        pd.setTitle(title);
        return pd;
    }
}
