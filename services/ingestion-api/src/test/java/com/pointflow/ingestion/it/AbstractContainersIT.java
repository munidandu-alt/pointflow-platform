package com.pointflow.ingestion.it;

import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.testcontainers.containers.MinIOContainer;
import org.testcontainers.containers.PostgreSQLContainer;
import org.testcontainers.kafka.KafkaContainer;
import org.testcontainers.utility.DockerImageName;

/**
 * Starts PostGIS 16, Kafka 3.8 (KRaft) and MinIO once per JVM (singleton containers, reused by every IT
 * class) and wires them into Spring.
 */
@SpringBootTest(webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT)
abstract class AbstractContainersIT {

    static final String BUCKET = "pointflow-raw";

    static final PostgreSQLContainer<?> POSTGIS = new PostgreSQLContainer<>(
            DockerImageName.parse("postgis/postgis:16-3.4").asCompatibleSubstituteFor("postgres"))
            .withDatabaseName("pointflow");

    static final KafkaContainer KAFKA = new KafkaContainer("apache/kafka:3.8.1");

    /** Override with TC_MINIO_IMAGE (any S3-compatible MinIO build). */
    static final MinIOContainer MINIO = new MinIOContainer(DockerImageName.parse(
            System.getenv().getOrDefault("TC_MINIO_IMAGE", "pgsty/minio:RELEASE.2026-08-04T00-00-00Z"))
            .asCompatibleSubstituteFor("minio/minio"));

    static {
        POSTGIS.start();
        KAFKA.start();
        MINIO.start();
    }

    @DynamicPropertySource
    static void props(DynamicPropertyRegistry r) {
        r.add("spring.datasource.url", POSTGIS::getJdbcUrl);
        r.add("spring.datasource.username", POSTGIS::getUsername);
        r.add("spring.datasource.password", POSTGIS::getPassword);
        r.add("spring.kafka.bootstrap-servers", KAFKA::getBootstrapServers);
        r.add("pointflow.s3.bucket", () -> BUCKET);
        r.add("pointflow.s3.endpoint", MINIO::getS3URL);
        r.add("pointflow.s3.public-endpoint", MINIO::getS3URL);
        r.add("pointflow.s3.access-key", MINIO::getUserName);
        r.add("pointflow.s3.secret-key", MINIO::getPassword);
        r.add("pointflow.s3.path-style", () -> "true");
    }
}
