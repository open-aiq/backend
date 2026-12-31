-- Modify "devices" table
ALTER TABLE "public"."devices" ADD COLUMN "screen" character varying NULL;
-- Drop index "firmware_releases_version_key" from table: "firmware_releases"
DROP INDEX "public"."firmware_releases_version_key";
-- Modify "firmware_releases" table
ALTER TABLE "public"."firmware_releases" ADD COLUMN "screen" character varying NOT NULL DEFAULT 'sh1106';
-- Create index "firmwarerelease_version_screen" to table: "firmware_releases"
CREATE UNIQUE INDEX "firmwarerelease_version_screen" ON "public"."firmware_releases" ("version", "screen");
-- Releases registered before this column take their screen from the file name
UPDATE "public"."firmware_releases" SET "screen" = 'ssd1306' WHERE "url" LIKE '%-ssd1306-%';
