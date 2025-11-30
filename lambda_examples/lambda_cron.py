import datetime

def lambda_handler(event, context):
    print("Lambda cron executed at:", datetime.datetime.utcnow().isoformat())
    return {"status": "ok"}
