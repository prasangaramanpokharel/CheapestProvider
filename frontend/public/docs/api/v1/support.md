# Support tickets

JWT-authenticated. A ticket has a subject + status and a thread of messages; `is_staff` marks
admin replies. Statuses: `open`, `pending`, `resolved`, `closed`.

## POST /api/v1/support/tickets
**Body:** `{ "subject": string, "message": string }`
**201 →**
```json
{ "id":"uuid","user_id":"uuid","subject":"Cannot log in","status":"open",
  "created_at":"…","updated_at":"…" }
```

## GET /api/v1/support/tickets
**200 →** `{ "data": [ Ticket, … ] }` (the caller's tickets).

## GET /api/v1/support/tickets/{id}
**200 →** `Ticket` **with messages**:
```json
{ "id":"…","subject":"…","status":"resolved","messages":[
    { "id":"…","body":"My key fails.","is_staff":false,"created_at":"…" },
    { "id":"…","body":"Refunded.","is_staff":true,"created_at":"…" } ] }
```
`404` if the ticket isn't yours.

## POST /api/v1/support/tickets/{id}/replies
**Body:** `{ "message": string }` → **200** the updated ticket (with messages).

## Admin
Admins manage all tickets — see [admin.md](admin.md): `GET /admin/tickets`,
`GET /admin/tickets/{id}`, `POST /admin/tickets/{id}/replies` (staff), `PATCH /admin/tickets/{id}`
(status).
