# API reference

Base URL: `http://localhost:8080`, or `http://localhost:3000/api` through the frontend.

Known issues with these endpoints are listed in [TODO.md](../TODO.md).

## Conventions

- Bodies are JSON, except `POST /posts`, which is multipart.
- Endpoints marked "auth" need `Authorization: Bearer <token>`. Tokens come from `/register` or `/login` and last 7 days. A missing, malformed or expired token returns `401`.
- Errors look like `{"error": "..."}`, sometimes with a `message`.
- Object fields are in PascalCase because the sqlc structs have no JSON tags.
- `401` means the token or credentials are bad, `404` that the post, user or comment does not exist, `409` that a username or email is taken. A `500` never includes details; they are in the server log.

## Endpoints

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/health` | no | `{"status":"ok"}` |
| GET | `/ping` | no | `{"message":"pong"}` |
| POST | `/register` | no | Create an account |
| POST | `/login` | no | Get a token |
| GET | `/profile` | yes | Current user |
| GET | `/profile/:id` | yes | Another user and their posts |
| PATCH | `/profile` | yes | Change username or email |
| DELETE | `/profile` | yes | Delete the account |
| PATCH | `/profile/changepassword` | yes | Change password |
| GET | `/feed` | yes | Latest posts from everyone |
| GET | `/posts` | yes | Your own posts, newest first |
| POST | `/posts` | yes | Upload a video post |
| GET | `/posts/:id` | yes | One post |
| PATCH | `/posts/:id` | yes | Change title or content |
| DELETE | `/posts/:id` | yes | Delete a post |
| GET | `/posts/:id/video/url` | yes | A temporary link to the video |
| GET | `/posts/:id/video` | yes, or a signed URL | The video file |
| PUT | `/posts/:id/like` | yes | Like a post |
| DELETE | `/posts/:id/like` | yes | Take the like back |
| GET | `/posts/:id/comments` | yes | Comments on a post, oldest first |
| POST | `/posts/:id/comments` | yes | Write a comment |
| DELETE | `/posts/:id/comments/:commentId` | yes | Delete a comment |

## Accounts

Through the frontend, `/register` and `/login` share a limit of 10 requests a minute per address (after a burst of 10) and then return `429`. The API itself has no limit, which is why Compose only publishes port 8080 on this machine.

### `POST /register`

```json
{"username": "ada", "email": "ada@example.com", "password": "at least 8 characters"}
```

Returns `200 {"token": "..."}`. Invalid input returns `400`; a username or email already in use returns `409`. Passwords need at least 8 characters and at most 72 bytes, the bcrypt limit.

### `POST /login`

```json
{"username": "ada", "password": "..."}
```

Returns `200 {"token": "..."}`. Wrong credentials return `401`, with the same message whether or not the username exists; a password under 8 characters returns `400`.

### `GET /profile`

Returns `{"user": User}`, where a `User` has `ID`, `Username`, `Email`, `CreatedAt` and `UpdatedAt`.

### `GET /profile/:id`

`:id` is a user ID, such as the `UserID` of a post. Returns the public part of the profile, without the email, and all of the user's posts, newest first. An unknown user returns `404`.

```json
{
  "user": {"ID": "...", "Username": "ada", "CreatedAt": "..."},
  "posts": [{"ID": "...", "UserID": "...", "Title": "...", "Content": "...", "CreatedAt": "..."}]
}
```

### `PATCH /profile`

Send `username`, `email` or both; empty or missing fields stay unchanged. Returns `{"message": "...", "user": User}`, or `409` if the name or email is taken.

### `DELETE /profile`

```json
{"password": "..."}
```

Permanently deletes the account with its posts, videos, likes and comments, and signs out every session. Returns `{"message": "..."}`, `400` without a password, or `401` if it is wrong.

### `PATCH /profile/changepassword`

```json
{"old_password": "...", "new_password": "..."}
```

Signs out every session, including this one. Returns `{"message": "...", "user": User, "token": "..."}` with a new token, `401` if `old_password` is wrong, or `400` if the new one breaks the length limits.

## Posts

A `Post`:

```json
{
  "ID": "6f1c...",
  "Url": "uploads/6f1c....mp4",
  "UserID": "a02b...",
  "Title": "Harbour at dawn",
  "Content": "Description text",
  "CreatedAt": "2026-01-01T06:00:00Z",
  "UpdatedAt": "2026-01-01T06:00:00Z"
}
```

`Url` is the server's storage path. To fetch the video, use `/posts/:id/video` or a link from `/posts/:id/video/url`.

### `GET /feed`

Returns the 30 newest posts at most. There is no paging, by design.

```json
{"posts": [{"ID": "...", "UserID": "...", "Title": "...", "Content": "...", "CreatedAt": "...", "Username": "ada"}]}
```

### `POST /posts`

Multipart form with `file` (the video), `title` (1 to 255 characters) and `content`.

```sh
curl -X POST http://localhost:8080/posts \
  -H "Authorization: Bearer $TOKEN" \
  -F "title=Harbour at dawn" -F "content=Filmed today" -F "file=@video.mp4"
```

Returns `{"message": "...", "post": Post}`, `400` without a file or title, `413` over 200 MB, or `415` if the content is not an MP4.

### `GET /posts/:id`

Returns `{"post": Post, "likes": 3, "liked": true}`. `liked` is whether you like it.

### `PATCH /posts/:id`

Only for the author; anyone else gets `404`. Send `title`, `content` or both; empty or missing fields stay unchanged. Returns `{"message": "...", "post": Post}`.

### `DELETE /posts/:id`

Returns `{"message": "...", "post": Post}` with the deleted post, and removes the video file. Only for the author; anyone else gets `404`.

### `GET /posts/:id/video/url`

Returns `{"url": "/posts/<id>/video?expires=...&signature=..."}`, relative to the base URL. The link works without a header, so `<video src>` can stream it. It is valid for 2 hours and only for this video. Anyone who has it can use it, and signing out or changing the password does not revoke it.

### `GET /posts/:id/video`

Returns the file and supports range requests. Send either the `Authorization` header or the `expires` and `signature` parameters of a signed URL. A changed or expired link returns `401`.

## Likes and comments

### `PUT /posts/:id/like` and `DELETE /posts/:id/like`

No body. Both return `{"likes": 3, "liked": true}` with the new state, and repeating them changes nothing.

### `GET /posts/:id/comments`

Returns all comments, oldest first.

```json
{"comments": [{"ID": "...", "PostID": "...", "UserID": "...", "Content": "...", "CreatedAt": "...", "Username": "ada"}]}
```

### `POST /posts/:id/comments`

Send `{"content": "..."}`, 1 to 2000 characters after trimming whitespace. Returns `{"message": "...", "comment": Comment}`.

### `DELETE /posts/:id/comments/:commentId`

For the author of the comment and the author of the post; anyone else gets `404`. Returns `{"message": "..."}`.
