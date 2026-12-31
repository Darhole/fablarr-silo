# The request API

How other apps ask Fablarr for books. Fablarr serves it; Fablarr for Silo is the first app to use it, and the Discord bot can use it later. Version 1.

Status: the plugin follows this. Fablarr serves it on its `requests` branch, which isn't live yet.

## Rules

- It lives under `/api/requests/v1` and has its own key, sent as `X-Api-Key`. The key opens nothing else in Fablarr, and Fablarr's own password doesn't open this.
- Answers never include release names, sites, seeders, file paths or download details.
- Fablarr keeps the requests, the limits and who may ask. The app only says who is asking.
- Asking only adds a book to the wanted list. The `TRACKER_ACCESS` lock and the automatic search setting still decide what happens next.

## Who is asking

Every call except `check` carries these headers. The app must get them from its own sign-in, never from something the person typed.

| Header | Example | Meaning |
|---|---|---|
| `X-Person-Id` | `silo:12:9f3a` | App, account and profile. Fablarr treats it as one opaque name |
| `X-Person-Name` | `Zo%C3%AB` | Name to show, percent-encoded |
| `X-Person-Admin` | `true` | Admins have no limit and don't need approval. Anything else means no |

Fablarr remembers each person it sees, so the admin can pick who may ask.

## Calls

### `GET /check`

For the connection test. Answers `{"app": "Fablarr", "version": 1}`.

### `GET /find?q=the+lantern+office`

`q` is 1 to 200 characters. Answers `{"books": [Book]}`, best match first.

### `GET /requests`

Answers `{"me": Me, "requests": [Request]}`, newest first.

### `POST /requests`

Send `{"bookId": "...", "kind": "audiobook"}`. Kind is `audiobook` or `ebook`. Answers `{"request": Request, "me": Me}`.

- Asking again for the same book and kind changes nothing and answers with the request that's already there, even a declined one.
- A book that's already in the library or on its way is joined: the person follows it, and it doesn't count toward their limit.
- Otherwise it's approved at once, or waits if Fablarr is set to ask the admin first.

### `DELETE /requests/{id}`

Withdraws the person's own request, while `canWithdraw` is true. That frees its place in their limit. If nobody else wants the book and it's only on the wanted list because of this request, it comes off the list. Answers `{"me": Me}`.

## Shapes

**Book**

```json
{
  "id": "k3f9",
  "title": "The Lantern Office", "subtitle": null,
  "authors": ["Idris Vane"], "narrators": ["Mara Holt"],
  "series": "Lantern Office", "seriesNo": "1",
  "year": 2021, "cover": "https://...",
  "audiobook": { "status": "available", "mine": false }, "ebook": null
}
```

- `id` names a search result. Fablarr remembers the latest few thousand until it restarts. After that, asking answers 404 and the person searches again. The app sends back only this ID, so it can't put made-up book details into Fablarr.
- `cover` is an `https://` address or null.
- `audiobook` and `ebook` say where each one is, with a status from the table below. `mine` is true if this person asked for it or follows it. Null means they can ask for it. Another person's request that is waiting or declined also shows as null.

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
| `looking` | Approved and on the wanted list, or needs the admin's attention |
| `downloading` | On its way |
| `available` | In the library |
| `declined` | The admin said no, or took the book off the list. `reason` may say why |

`canWithdraw` is true while the status is `waiting` or `looking`.

**Me**

```json
{ "name": "Zoë", "canAsk": true, "limit": { "max": 10, "days": 7, "left": 6, "nextAt": 1767657600000 } }
```

- `canAsk` is false for someone the admin hasn't allowed. They can still see their requests.
- `limit` is null for someone without one, such as an admin. Audiobooks and ebooks count together. Declined, withdrawn and joined requests don't count.
- `nextAt` is when the next place frees up, or null if none is used.

## Errors

`{"error": "A sentence the person can read"}` with one of these. The app shows the sentence for 400, 403, 404 and 409.

| Code | When |
|---|---|
| 400 | Something is missing or wrong in the call |
| 401 | The key is wrong or missing |
| 403 | This person may not ask |
| 404 | No such request of theirs, or the search result has expired |
| 409 | They've reached their limit, or it's too late to withdraw |
| 502 | The book lookups can't be reached |

## Notes for adding this to Fablarr

- Check the request key before the page password, since these calls don't have the password.
- Silo reaches it as `http://fablarr:8787`, so `fablarr` has to be in `ALLOWED_HOSTS` and both containers have to share a network.
- Refuse every call while no request key is set.
