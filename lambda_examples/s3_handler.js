exports.handler = async (event) => {
    const record = event.Records[0];
    const bucket = record.s3.bucket.name;
    const key = record.s3.object.key;

    console.log(`File uploaded: s3://${bucket}/${key}`);

    return { bucket, key };
};
