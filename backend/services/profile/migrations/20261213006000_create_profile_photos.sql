-- +goose Up
CREATE TABLE profile_photos (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id uuid NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    position int NOT NULL CHECK (position BETWEEN 1 AND 3),
    image_s3_link text NOT NULL CHECK (btrim(image_s3_link) <> ''),
    UNIQUE (profile_id, position)
);

INSERT INTO profile_photos (profile_id, position, image_s3_link)
SELECT id, 1, image_s3_link
FROM profiles
WHERE btrim(image_s3_link) <> '';

-- +goose Down
DROP TABLE profile_photos;
