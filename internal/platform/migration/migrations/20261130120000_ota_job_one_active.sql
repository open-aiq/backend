-- Keep only the newest in-flight job per device so the unique index can be built.
-- Older in-flight jobs can no longer progress (only the newest job does).
UPDATE "public"."ota_jobs" SET "status" = 'cancelled', "updated_at" = now()
WHERE "status" IN ('approved', 'downloading', 'installing')
  AND "id" NOT IN (
    SELECT DISTINCT ON ("device_id") "id" FROM "public"."ota_jobs"
    WHERE "status" IN ('approved', 'downloading', 'installing')
    ORDER BY "device_id", "created_at" DESC
  );
-- Create index "otajob_device_id_active" to table: "ota_jobs"
CREATE UNIQUE INDEX "otajob_device_id_active" ON "public"."ota_jobs" ("device_id") WHERE (status IN ('approved', 'downloading', 'installing'));
