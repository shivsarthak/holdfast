# HTTP API

Holdfast exposes a JSON API under `/api`. Authentication is a server-side session
carried in an `HttpOnly` cookie (`holdfast_session`) established by `POST /api/login`.
Request and response bodies are JSON with `snake_case` fields; timestamps are
ISO-8601 strings. The canonical route table lives in `internal/server/app.go`, and
the frontend's wire types in `web/src/lib/api/types.ts` mirror the response shapes
exactly.

Errors use conventional status codes (`400`, `401`, `403`, `404`, `409`…) with a JSON
body describing the problem.

## Endpoint reference

Auth column: **—** anonymous · **user** any signed-in user · **admin** admin session.

### Health and authentication

| Method | Path             | Auth  | Description                                                       |
| ------ | ---------------- | ----- | ----------------------------------------------------------------- |
| GET    | `/healthz`       | —     | Liveness probe; returns `{"status":"ok"}`.                        |
| GET    | `/api/bootstrap` | —     | Whether the one-time admin bootstrap is still available.          |
| POST   | `/api/bootstrap` | —     | Create the first admin account. Works exactly once per instance.  |
| POST   | `/api/login`     | —     | Verify credentials and set the session cookie. Returns the user and their `root_folder_id`. |
| POST   | `/api/logout`    | user  | Destroy the current session.                                      |
| GET    | `/api/session`   | user  | The current user and their `root_folder_id`.                      |

### User management

| Method | Path              | Auth  | Description                                                        |
| ------ | ----------------- | ----- | ------------------------------------------------------------------ |
| GET    | `/api/users`      | admin | List accounts with role, root folder, timestamps, and used bytes.  |
| POST   | `/api/users`      | admin | Create a user; the response includes the new `root_folder_id`.     |
| DELETE | `/api/users/{id}` | admin | Delete a user and their data.                                      |

### Folders

| Method | Path                        | Auth | Description                                                                  |
| ------ | --------------------------- | ---- | ---------------------------------------------------------------------------- |
| GET    | `/api/folders/{id}`         | user | Folder contents: subfolders, files, ancestor chain, and shared-item markers. |
| POST   | `/api/folders/{id}/folders` | user | Create a subfolder (`{"name": "..."}`).                                      |
| PATCH  | `/api/folders/{id}`         | user | Rename a folder (`{"name": "..."}`).                                         |
| DELETE | `/api/folders/{id}`         | user | Soft-delete a folder into the trash.                                         |
| POST   | `/api/folders/{id}/move`    | user | Move files/folders into this folder. Colliding names are auto-renamed (`report.pdf` → `report (1).pdf`); the response returns items as they landed. |
| POST   | `/api/folders/{id}/copy`    | user | Copy files/folders into this folder; same collision behavior as move.        |

### Uploads (tus protocol)

Resumable chunked uploads implementing [tus 1.0.0](https://tus.io). All three
requests require the `Tus-Resumable: 1.0.0` header.

| Method | Path                        | Auth | Description                                                                     |
| ------ | --------------------------- | ---- | ------------------------------------------------------------------------------- |
| POST   | `/api/folders/{id}/uploads` | user | Create an upload into a folder. Send `Upload-Length` and `Upload-Metadata` (base64-encoded `filename` and `filetype`); the `Location` header is the upload URL. |
| HEAD   | `/api/uploads/{id}`         | user | Current `Upload-Offset`, for resuming.                                          |
| PATCH  | `/api/uploads/{id}`         | user | Append a chunk at `Upload-Offset`. The final chunk's response carries the new file's ID in the `Holdfast-File-ID` header. |

### Files

| Method | Path                       | Auth | Description                                             |
| ------ | -------------------------- | ---- | -------------------------------------------------------- |
| PATCH  | `/api/files/{id}`          | user | Rename a file (`{"name": "..."}`).                       |
| DELETE | `/api/files/{id}`          | user | Soft-delete a file into the trash.                       |
| GET    | `/api/files/{id}/download` | user | Stream the file content.                                 |
| GET    | `/api/files/{id}/preview`  | user | Cached preview image, or a not-available response.       |

### Trash

| Method | Path                              | Auth | Description                              |
| ------ | --------------------------------- | ---- | ----------------------------------------- |
| GET    | `/api/trash`                      | user | List the user's trashed items.            |
| DELETE | `/api/trash`                      | user | Empty the trash (permanent).              |
| POST   | `/api/trash/files/{id}/restore`   | user | Restore a trashed file.                   |
| POST   | `/api/trash/folders/{id}/restore` | user | Restore a trashed folder.                 |

### Share links

Owner-side management requires a session; resolution and download by token are
anonymous — possession of the token is the grant.

| Method | Path                                            | Auth | Description                                                       |
| ------ | ----------------------------------------------- | ---- | ------------------------------------------------------------------ |
| POST   | `/api/files/{id}/share-links`                   | user | Create a share link for a file (optional `{"label": "..."}`).      |
| POST   | `/api/folders/{id}/share-links`                 | user | Create a share link for a folder.                                  |
| GET    | `/api/files/{id}/share-links`                   | user | List links for a file.                                             |
| GET    | `/api/folders/{id}/share-links`                 | user | List links for a folder.                                           |
| GET    | `/api/share-links`                              | user | All of the owner's links, joined with target name and availability. |
| DELETE | `/api/share-links/{id}`                         | user | Revoke a link.                                                     |
| GET    | `/api/share-links/{token}`                      | —    | Resolve a link to its target metadata.                             |
| GET    | `/api/share-links/{token}/download`             | —    | Download a shared file.                                            |
| GET    | `/api/share-links/{token}/folders/{id}`         | —    | Browse a folder inside a shared subtree.                           |
| GET    | `/api/share-links/{token}/files/{id}/download`  | —    | Download a file inside a shared subtree.                           |

### Search, usage, and administration

| Method | Path                   | Auth  | Description                                                     |
| ------ | ---------------------- | ----- | ---------------------------------------------------------------- |
| GET    | `/api/search?q=...`    | user  | Filename search over the user's own active files and folders.    |
| GET    | `/api/storage-usage`   | user  | The user's total stored bytes (trashed items count until purge). |
| POST   | `/api/admin/reconcile` | admin | Run a reconcile scan on demand.                                  |

## Walkthrough with curl

The examples assume a local server:

```sh
BASE=http://localhost:8080
ADMIN_COOKIE=/tmp/holdfast-admin-cookie.txt
USER_COOKIE=/tmp/holdfast-user-cookie.txt
```

Bootstrap the first admin (works exactly once):

```sh
curl -sS -X POST "$BASE/api/bootstrap" \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"correct horse battery staple"}'
```

Log in and check the session:

```sh
curl -sS -c "$ADMIN_COOKIE" -X POST "$BASE/api/login" \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"correct horse battery staple"}'

curl -sS -b "$ADMIN_COOKIE" "$BASE/api/session"
```

Create a user as the admin. Save the returned `root_folder_id` — it is the user's
private root folder:

```sh
curl -sS -b "$ADMIN_COOKIE" -X POST "$BASE/api/users" \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"alice password"}'
```

Log in as that user to operate on their tree:

```sh
curl -sS -c "$USER_COOKIE" -X POST "$BASE/api/login" \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"alice password"}'
```

Create and list a folder:

```sh
ROOT_FOLDER_ID=<alice-root-folder-id>

curl -sS -b "$USER_COOKIE" -X POST "$BASE/api/folders/$ROOT_FOLDER_ID/folders" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Projects"}'

curl -sS -b "$USER_COOKIE" "$BASE/api/folders/$ROOT_FOLDER_ID"
```

Upload a file with tus. The filename and content type are base64-encoded in
`Upload-Metadata`:

```sh
BODY='hello from holdfast'
LEN=$(printf '%s' "$BODY" | wc -c | tr -d ' ')
NAME=$(printf 'hello.txt' | base64)
TYPE=$(printf 'text/plain' | base64)

UPLOAD_URL=$(curl -sS -i -b "$USER_COOKIE" -X POST "$BASE/api/folders/$ROOT_FOLDER_ID/uploads" \
  -H 'Tus-Resumable: 1.0.0' \
  -H "Upload-Length: $LEN" \
  -H "Upload-Metadata: filename $NAME,filetype $TYPE" \
  | awk -F': ' 'tolower($1)=="location" {gsub("\r","",$2); print $2}')

printf '%s' "$BODY" | curl -sS -i -b "$USER_COOKIE" -X PATCH "$UPLOAD_URL" \
  -H 'Tus-Resumable: 1.0.0' \
  -H 'Upload-Offset: 0' \
  -H 'Content-Type: application/offset+octet-stream' \
  --data-binary @-
```

The completed PATCH response includes `Holdfast-File-ID`. Use that ID for file
operations:

```sh
FILE_ID=<holdfast-file-id>

curl -sS -b "$USER_COOKIE" "$BASE/api/files/$FILE_ID/download"

curl -sS -b "$USER_COOKIE" -X PATCH "$BASE/api/files/$FILE_ID" \
  -H 'Content-Type: application/json' \
  -d '{"name":"renamed.txt"}'

curl -sS -b "$USER_COOKIE" "$BASE/api/files/$FILE_ID/preview"
```

Create a share link; the response includes an anonymous `url` that resolves metadata
and downloads without any session:

```sh
curl -sS -b "$USER_COOKIE" -X POST "$BASE/api/files/$FILE_ID/share-links" \
  -H 'Content-Type: application/json' \
  -d '{}'

SHARE_URL=<share-link-url>
curl -sS "$SHARE_URL"
curl -sS "$SHARE_URL/download"
```

Trash, restore, search, and usage:

```sh
curl -sS -b "$USER_COOKIE" -X DELETE "$BASE/api/files/$FILE_ID"
curl -sS -b "$USER_COOKIE" "$BASE/api/trash"
curl -sS -b "$USER_COOKIE" -X POST "$BASE/api/trash/files/$FILE_ID/restore"

curl -sS -b "$USER_COOKIE" "$BASE/api/search?q=report"
curl -sS -b "$USER_COOKIE" "$BASE/api/storage-usage"
```

Run a reconcile scan on demand as an admin:

```sh
curl -sS -b "$ADMIN_COOKIE" -X POST "$BASE/api/admin/reconcile" \
  -H 'Content-Type: application/json' \
  -d '{}'
```
