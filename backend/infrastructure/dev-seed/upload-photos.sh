#!/bin/sh
set -eu
mc alias set dev-seed http://minio:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null
for suffix in 000000000001 000000000002 000000000003 000000000004 000000000006 000000000007; do
    object="dev-seed/$MINIO_BUCKET_NAME/avatars/user-de000000-0000-4000-8000-$suffix/photo-dev-seed.jpg"
    # Existing objects, including edited fixtures, must not be overwritten.
    if ! mc stat "$object" >/dev/null 2>&1; then
        mc cp --attr 'Content-Type=image/jpeg' /dev-seed/assets/photo.jpg "$object"
    fi
done
