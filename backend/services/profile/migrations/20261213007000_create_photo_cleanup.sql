-- +goose Up
CREATE TABLE profile_photo_cleanup (
    object_key text PRIMARY KEY,
    delete_after timestamptz NOT NULL
);

CREATE INDEX profile_photo_cleanup_due_idx ON profile_photo_cleanup (delete_after, object_key);
CREATE INDEX profile_photos_image_link_idx ON profile_photos (image_s3_link);
CREATE INDEX profiles_image_link_idx ON profiles (image_s3_link) WHERE image_s3_link IS NOT NULL;

-- +goose Down
DROP INDEX profiles_image_link_idx;
DROP INDEX profile_photos_image_link_idx;
DROP TABLE profile_photo_cleanup;
