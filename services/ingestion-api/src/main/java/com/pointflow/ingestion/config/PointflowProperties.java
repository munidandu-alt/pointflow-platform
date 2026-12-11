package com.pointflow.ingestion.config;

import java.time.Duration;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.boot.context.properties.bind.DefaultValue;

@ConfigurationProperties(prefix = "pointflow")
public record PointflowProperties(S3 s3) {

    /**
     * Object storage settings. Blank {@code endpoint}/{@code accessKey} means "real AWS S3 with the
     * default credentials chain" (ECS task role).
     */
    public record S3(
            String bucket,
            @DefaultValue("ap-southeast-2") String region,
            String endpoint,
            String publicEndpoint,
            String accessKey,
            String secretKey,
            @DefaultValue("false") boolean pathStyle,
            @DefaultValue("15m") Duration presignTtl) {}
}
