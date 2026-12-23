# Fix and to-do list

Work test-first: write a failing test, then fix. Run everything with `./scripts/test.sh`.

## Fixes

- [ ] **F10 Change the database password** that was in `scripts/db_migrate.sh`, if it is used anywhere. It is gone from the script but still in the git history, like the old `frontend/.env.local`.
- [ ] **F16 About 100 MB of test videos are in git.** Removing them from the history means rewriting it and force-pushing.
- [ ] **F18 Changing the password does not sign out other devices.** Tokens stay valid for up to 7 days. Needs a token version on `users` and a database lookup in the middleware.

### Done

- [x] F1 Only the author can edit or delete a post
- [x] F2 Password hashes no longer leave the API
- [x] F3 The server refuses to start without a strong `SECRET_STRING`
- [x] F4 `db_migrate.sh` never drops the database
- [x] F5 Uploads must be MP4 (checked by content), at most 200 MB, with a valid title
- [x] F6 Video files are removed with their post and after failed inserts
- [x] F7 No post is created if the video can't be saved
- [x] F8 New passwords need 8 characters to 72 bytes
- [x] F9 Login and registration are rate limited in nginx
- [x] F11 Correct status codes, no database errors sent to clients
- [x] F12 The ranker health check works
- [x] F13 Scripts work from any checkout
- [x] F14 Startup fails visibly if the database or port is unavailable
- [x] F15 Login does not reveal which usernames exist
- [x] F17 Lists are never `null`; the text field is `content` everywhere

## To do

### Frontend

- [x] Sign in, register, sign out
- [x] Finite feed, videos load on click
- [x] Post a video; edit and delete your own
- [x] Change profile and password
- [ ] Stream videos. They currently download completely before playing, because the endpoint needs a header that `<video src>` can't send. Short-lived signed video URLs would solve it.
- [ ] Upload progress and cancel
- [ ] Profile pages for other users

### Backend and infrastructure

- [x] `GET /feed`, `GET /posts/:id`
- [ ] Run migrations as part of `docker compose up`
- [ ] Run `scripts/test.sh` in CI
- [ ] Indexes on `posts.created_at` and `posts.user_id`
- [ ] Decide what the ranker is for. The feed is chronological and nothing calls the ranker; ranking may also conflict with "unaddictive".
- [ ] Email verification and password reset
- [ ] Account deletion, including the user's video files
- [ ] HTTPS and a production deployment
