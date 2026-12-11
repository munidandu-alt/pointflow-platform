package com.pointflow.ingestion.service;

public class UploadNotFoundException extends RuntimeException {
    public UploadNotFoundException(String bucket, String key) {
        super("no object at s3://" + bucket + "/" + key + " - upload the file to the presigned URL first");
    }
}
