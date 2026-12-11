package com.pointflow.ingestion.storage;

import com.pointflow.ingestion.config.PointflowProperties;
import java.net.URL;
import java.time.Instant;
import org.springframework.stereotype.Component;
import software.amazon.awssdk.services.s3.S3Client;
import software.amazon.awssdk.services.s3.model.HeadObjectRequest;
import software.amazon.awssdk.services.s3.model.NoSuchKeyException;
import software.amazon.awssdk.services.s3.model.PutObjectRequest;
import software.amazon.awssdk.services.s3.model.S3Exception;
import software.amazon.awssdk.services.s3.presigner.S3Presigner;
import software.amazon.awssdk.services.s3.presigner.model.PutObjectPresignRequest;

/** S3 / MinIO access: presigned uploads and existence checks. */
@Component
public class ObjectStorage {

    private final S3Client s3;
    private final S3Presigner presigner;
    private final PointflowProperties props;

    public ObjectStorage(S3Client s3, S3Presigner presigner, PointflowProperties props) {
        this.s3 = s3;
        this.presigner = presigner;
        this.props = props;
    }

    public String defaultBucket() {
        return props.s3().bucket();
    }

    public PresignedUpload presignPut(String bucket, String key) {
        var request = PutObjectPresignRequest.builder()
                .signatureDuration(props.s3().presignTtl())
                .putObjectRequest(PutObjectRequest.builder().bucket(bucket).key(key).build())
                .build();
        var presigned = presigner.presignPutObject(request);
        return new PresignedUpload(presigned.url(), presigned.expiration());
    }

    public boolean exists(String bucket, String key) {
        try {
            s3.headObject(HeadObjectRequest.builder().bucket(bucket).key(key).build());
            return true;
        } catch (NoSuchKeyException e) {
            return false;
        } catch (S3Exception e) {
            if (e.statusCode() == 404) {
                return false;
            }
            throw e;
        }
    }

    public record PresignedUpload(URL url, Instant expiresAt) {}
}
