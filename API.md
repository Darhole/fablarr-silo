# The request API

How other apps ask Fablarr for books. Version 1.

## Rules

- It lives under `/api/requests/v1` and has its own key, sent as `X-Api-Key`. The key opens nothing else in Fablarr, and Fablarr's own password doesn't open this.
- Answers never include release names, sites, seeders, file paths or download details.
- Fablarr keeps the requests, the limits and who may ask. The app only says who is asking.
- A request can wait for approval, add a wanted book or follow an existing one. The `TRACKER_ACCESS` lock and the automatic search setting still decide what happens next.

Finish Fablarr setup and [configure access](docs/setup.md#1-get-fablarr-ready) first. Send JSON with `Content-Type: application/json`. Fablarr reads up to 100,000 bytes for a request body. Success returns HTTP 200 and JSON. Times are Unix milliseconds.

## Who is asking

Every call except `check` carries these headers. The app must get them from its own sign-in, never from something the person typed.

| Header | Example | Meaning |
|---|---|---|
| `X-Person-Id` | `silo:12:9f3a` | The app, account and profile, always the same for one person. 1 to 200 letters, digits, `_`, `:`, `.` or `-` |
| `X-Person-Name` | `Zo%C3%AB%20%28sam%29` | Name to show, percent-encoded. The plugin adds the username if it differs. Fablarr trims the decoded name to 100 characters and uses `Someone` for an empty or malformed name |
| `X-Person-Admin` | `true` | Admins have no limit and don't need approval. Anything else means no |

Fablarr trusts these headers. Keep the key on the server. Use distinct IDs across servers sharing a key. The plugin uses `silo:<user ID>:<profile ID>`, so two Silo servers can assign the same ID.

## Calls

### `GET /check`

For the connection test. Answers `{"app": "Fablarr", "version": 1}`.

### `GET /find?q=the+lantern+office`

`q` is 1 to 200 characters. Answers `{"books": [Book]}`, from several catalogues with duplicates removed.

Fablarr budgets about 6.5 seconds for catalogue and series lookups. Allow two simultaneous lookups per profile. Once six profiles are active, Fablarr refuses new lookups. In any minute it accepts up to 30 per profile and 120 overall. These limits are separate from request changes.

### `GET /requests`

Answers `{"me": Me, "requests": [Request]}`, newest first. For long histories, Fablarr returns the newest requests that fit in 1.9 MB. To get older entries, use `GET /requests?before=123` with the last request ID from the previous page. Send 1–15 digits without a leading zero. Stop on an empty page. Library Card displays only the first page. Limits always include the full history.

### `POST /requests`

Send `{"bookId": "...", "kind": "audiobook"}`. Kind is `audiobook` or `ebook`. Answers `{"request": Request, "me": Me}`.

- Asking again for the same book and kind changes nothing and answers with the request that's already there, even a declined one. If a declined book is on the list after all, asking joins it.
- A book that's already wanted, on its way or in the library is joined: the person follows it, and it doesn't count toward their limit.
- Otherwise it's approved at once, or waits if Fablarr is set to ask the admin first.

### `DELETE /requests/{id}`

Withdraws the person's own request, while `canWithdraw` is true. That frees its place in their limit. A book that's on the wanted list because someone asked for it comes off once nobody wants it. A book the admin added stays. Answers `{"me": Me}`.

## Shapes

**Book**

```json
{
  "id": "8032cf312ab560af",
  "title": "The Lantern Office", "subtitle": null,
  "authors": ["Idris Vane"], "narrators": ["Mara Holt"],
  "series": "Lantern Office", "seriesNo": "1", "seriesTotal": 4,
  "year": 2021, "cover": "https://...",
  "kinds": ["audiobook", "ebook"],
  "audiobook": { "status": "available", "mine": false }, "ebook": null
}
```

- `id` names a search result. Fablarr remembers the 3,000 most recent distinct results across all profiles in memory. After eviction or restart, repeat the lookup if the ID returns 404. The app sends back only this ID, so it can't put made-up book details into Fablarr.
- `cover` is an `https://` address or null.
- `seriesTotal` is how many numbered books the series has, or null if that isn't known yet.
- `kinds` says which kinds the result suits, for filtering. `audiobook` is there if a catalogue lists a recording, and `ebook` unless the title is a full-cast or dramatized edition. A kind also appears whenever its status is visible, including a personal waiting or declined request. It's only a guide: either kind can be asked for.
- `audiobook` and `ebook` say where each one is, with a status from the table below. `mine` is true if this person asked for it or follows it. Null means no status is visible. Check `canAsk` and `limit.left` before offering a new request. Another person's request that is waiting or declined also shows as null.

**Request**

```json
{
  "id": 41, "kind": "audiobook",
  "title": "The Lantern Office", "authors": ["Idris Vane"], "cover": null,
  "status": "looking", "reason": null,
  "askedAt": 1767052800000, "canWithdraw": true
}
```

| Status | Meaning |
|---|---|
| `waiting` | The admin hasn't decided yet |
| `looking` | Approved and on the wanted list |
| `downloading` | On its way. Also when the download needs the admin's attention |
| `available` | In the library |
| `declined` | The admin said no, or took the book off the list. `reason` may say why |

`canWithdraw` is true while the status is `waiting` or `looking`.

**Me**

```json
{ "name": "Zoë (sam)", "canAsk": true, "limit": { "max": 10, "days": 7, "left": 6, "nextAt": 1767657600000 } }
```

- `canAsk` is false for someone the admin hasn't allowed. They can still look up titles, see their requests and withdraw eligible ones. Following requires permission but no spare allowance.
- `limit` is null for someone without one, such as an admin. Audiobooks and ebooks count together. Declined, withdrawn and joined requests don't count.
- `nextAt` is when the next place frees up, or null if none is due, including a zero limit.

## Errors

`{"error": "A sentence the person can read"}` with one of these. Library Card shows Fablarr’s message for ordinary refusals, including 429. It gives a generic connection error for 401, server errors, invalid JSON, replies over 2 MiB or replies containing the request key. The plugin refuses redirects and times out after eight seconds.

| Code | When |
|---|---|
| 400 | Something is missing or wrong in the call |
| 401 | Requests are off or the key is wrong, missing or changed during a POST |
| 403 | Setup is incomplete, the host is unknown or this person may not ask |
| 404 | Unknown route, expired result or no such request for this profile |
| 409 | They've reached their limit, or it's too late to withdraw |
| 429 | Too many simultaneous key checks (five in progress), book lookups or request changes. Asking and withdrawing share a limit of 30 changes per profile and 240 across all profiles per minute. Wait for capacity before retrying |
| 502 | The book lookups can't be reached |
