# Medlink Frontend — Feature Plan

This document lists the frontend features we need to build, derived from the
current capabilities of `medlink-api` and the product-level gaps we identified.

Each feature is tagged:

- **[UX]** — Pure UI/UX improvement on top of existing backend.
- **[Workaround]** — Frontend masks a backend limitation; safe but imperfect.
- **[Needs Backend]** — Must not be implemented in the frontend alone; listed
  here only so we don't forget it when backend work lands.

The five role surfaces are: **Patient**, **Doctor**, **Dept Admin**,
**Org Admin**, **Admin (platform)**. Most cross-cutting features are listed
under "Shared".

---

## 0. Session, Auth, and Role Routing

Status: we already have `RequireRole`, `(auth)/signup`, role-specific
`(private)/<role>` roots. These features fill out that shell.

### 0.1 Unified login [UX]

- Single `/login` form (`email_or_phone_or_iin` + `password`) calling
  `POST /user/login`.
- Store JWT + expiry; attach `Authorization: Bearer` to every request.
- On success, route user to the right root based on their roles from `/user`
  (see 0.3).

### 0.2 Signup [UX]

- Form matching `SignUpInput` (avatar, first/last name, IIN, phone, email,
  password, birth date, gender, address).
- Inline validation: IIN format, phone format, password strength, matching
  passwords.
- On 409 "user exists" → suggest login or password reset (password reset is
  Needs Backend — see 0.6).

### 0.3 Role-aware landing [UX]

- After login, call `GET /user` to resolve roles.
- Pick the highest-privilege dashboard the user has:
  `admin > org-admin > dept-admin (doctor w/ flag) > doctor > patient`.
- If the user is a doctor, also fetch `GET /user/doctor/verification` so we
  can branch the doctor UX immediately (pending / approved / rejected / revoked).

### 0.4 Role switcher [UX]

- If a user holds multiple roles (e.g. admin + patient), show a switcher in the
  top bar that navigates between the respective root areas.

### 0.5 Session expiry handling [UX]

- Intercept `401`s, clear token, redirect to `/login` with a "your session
  expired" toast.
- Warn 2 minutes before JWT expiry with a silent "keep me signed in" prompt.

### 0.6 Forgot password / Email verification / 2FA [Needs Backend]

- Not available in the current API. Do not build a fake flow. When endpoints
  land, add: forgot-password, verify-email-after-signup, 2FA enrollment for
  admins.

---

## 1. Patient

### 1.1 Discover doctors [UX]

- Browse organizations → departments → doctors.
- Endpoints: `GET /organizations`, `GET /organizations/{org_id}/departments`,
  `GET /organizations/{org_id}/departments/{dept_id}/doctors`.
- Filters: specialty (from `position`), language, price (if exposed),
  availability window.

### 1.2 "Verified by Medlink" trust signals [UX]

- On doctor cards and doctor profile, show a verified badge only when the
  doctor's `verification_status == approved`.
- If the backend doesn't currently expose verification status on the
  patient-facing doctor list → flag as [Needs Backend]. We should not assume
  approval just because a doctor appears in the list.

### 1.3 Book appointment [UX]

- View schedule: `GET /organizations/.../doctors/{doc_dept_id}/schedule`.
- Create appointment: `POST /organizations/.../doctors/{doc_dept_id}/appointments`.
- Show `appt_duration_in_minutes` from the doctor_department.

### 1.4 My appointments [UX]

- `GET /user/me/appointments` — upcoming, past, cancelled tabs.
- Cancel flow with confirmation.
- Join video call button when backend returns a LiveKit token.

### 1.5 Chats with doctors [UX]

- `GET /user/me/chats` list.
- Open chat: REST `GET/POST /user/me/chats/{chat_id}/messages`.
- Realtime: subscribe to `/user/ws/chats` WebSocket.
- Unread badges, typing indicator (if backend emits it), basic attachments
  only if backend supports (otherwise skip).

### 1.6 Profile management [UX]

- View/edit via `/user/me` profile endpoints.
- Avatar upload if backend supports (otherwise text-only).

---

## 2. Doctor

The doctor UX is dominated by one product rule: **what the doctor can do
depends on `verification_status`**.

### 2.1 Verification status banner [UX]

Top-of-page, persistent until `approved`:

- `pending`: "Your verification is under review. We'll let you know when it's
  done." Disable department/schedule/appointment/chat tabs.
- `rejected`: Show rejection reason prominently. Link to 2.3 resubmit flow.
- `revoked`: Show revocation reason with stronger warning wording ("Your
  approval was revoked on <date>"). Same disabled-tabs treatment.
- `approved`: hide banner; all tabs enabled.

### 2.2 Become-a-doctor form [UX]

- `POST /user/doctor` with `CreateProfileInput` (education, experience,
  license number, country, issued_at, expires_at).
- Client-side validation: non-empty license number/country, license dates.
- After submit, route to 2.1 (pending).

### 2.3 Resubmit after rejection [Workaround]

Backend currently only lets `PUT /user/doctor` update `education` and
`experience` — not license fields. For rejections about licensing:

1. Show a clear "Your license data was rejected. Fixing it requires resetting
   your profile." dialog.
2. Offer a guided flow: `DELETE /user/doctor` → `POST /user/doctor` with new
   license fields.
3. Warn that department memberships will need to be re-created (see 2.6).
4. Log this flow's usage so we can prioritize a real backend "resubmit"
   endpoint.

### 2.4 My verification page [UX]

- `GET /user/doctor/verification` — show status, license details, verifier,
  dates, reason.
- "Refresh" button (since there are no push notifications; see 5.1).

### 2.5 License expiry self-check [Workaround]

- On login, compare `license_expires_at` against today.
- If expired: show a dismissible warning "Your license expired <N> days ago."
- Do NOT block actions in the UI — this is a nag, not enforcement. Real
  enforcement is [Needs Backend] (auto-revoke job).

### 2.6 My departments (a.k.a. "Where I practice") [UX]

Backend allows a doctor to self-assign to any department. This is a product
flaw we cannot fix in the frontend, but we can soften it:

- `GET /user/doctor/departments` — list my departments.
- `POST /user/doctor/departments` — hidden behind a "Request to join an
  organization" wording. The UI should explain to the doctor that the clinic
  may remove them if the join wasn't coordinated.
- `PUT /user/doctor/departments/{doc_dept_id}` — update position, description,
  default appointment duration.
- `PATCH .../status` — activate/deactivate a single department.
- `DELETE .../{doc_dept_id}` — leave department.

### 2.7 "Pause all practice" macro [Workaround]

One button that iterates over my departments and sets `is_active=false` on
each via `PATCH .../status`. Restore button does the reverse. Compensates for
the lack of a first-class "away" state.

### 2.8 Schedule management [UX]

- `GET/POST/PUT/DELETE /user/doctor/departments/{doc_dept_id}/schedule`.
- Weekly calendar view; drag to create slots; recurring patterns if backend
  supports it.

### 2.9 Appointments [UX]

- `GET /user/doctor/departments/{doc_dept_id}/appointments`.
- Start video call (LiveKit token from backend).
- Reschedule / cancel with reason; notify patient in-app (see 5.1).

### 2.10 Chats [UX]

- `GET /user/doctor/departments/{doc_dept_id}/chats`.
- Same WebSocket feed as patient (2.5 of that section).

### 2.11 My profile [UX]

- `GET/PUT /user/doctor` for education + experience (license fields locked;
  see 2.3).
- Avatar, bio, languages once backend exposes them.

---

## 3. Dept Admin

A dept admin is, today, a doctor with the `is_dept_admin` flag set on at
least one `doctor_department`. Frontend should treat "dept admin" as a mode a
doctor enters for a given department, not a separate account.

### 3.1 Dept admin switch [UX]

- In the doctor UI, if any of my departments has dept-admin rights, show a
  "Manage this department" link that takes me into the `/dept-admin/...`
  area scoped to that `dept_id`.

### 3.2 Doctors of my department [UX]

- `GET /user/dept-admin/departments/{dept_id}/doctors` — list, filter by
  active/inactive.
- `PATCH .../{doc_dept_id}/status` — activate / deactivate.
- `DELETE .../{doc_dept_id}` — remove doctor from department.
- UI should clearly warn that "removing a doctor kicks them from this
  department immediately; existing appointments may be affected."

### 3.3 Department schedule overview [UX]

- `GET /user/dept-admin/departments/{dept_id}/doctors/{doc_dept_id}/schedule`
  for all doctors.
- Aggregate weekly view so the dept admin sees coverage.

### 3.4 Department appointments [UX]

- `GET .../doctors/{doc_dept_id}/appointments`.
- Read-only overview; filter by status, doctor, date range.

### 3.5 My department settings [UX]

- `GET/PUT /user/dept-admin/departments/{dept_id}` for department metadata
  that this role is allowed to edit.

### 3.6 "Approve doctor joining my department" [Needs Backend]

- Product-critical. Today any doctor can self-join. Until backend adds a
  request/approve flow, the dept admin's only remedy is reactive deletion.
  Plan the UI for it: a "Pending join requests" inbox — leave it unbuilt but
  documented.

---

## 4. Org Admin

### 4.1 My organizations [UX]

- `GET /user/org-admin/organizations` — list (usually 1).
- `PUT` for organization metadata if allowed.

### 4.2 Org admins [UX]

- `GET/POST/DELETE /user/org-admin/organizations/{org_id}/admins`.
- Add by user id (or email — [Needs Backend] if not supported).

### 4.3 Departments [UX]

- `CRUD /user/org-admin/organizations/{org_id}/departments`.
- Toggle `is_enabled` / `is_active`.

### 4.4 Doctors of a department [UX]

- `GET /user/org-admin/organizations/{org_id}/departments/{dept_id}/doctors`.
- `PATCH .../{doc_dept_id}/admin` to grant/revoke dept-admin flag.
- Same caveat as 3.2 about self-joining doctors. Surface a "doctor self-joined
  on <date> via the public signup flow" note if the data allows.

### 4.5 Appointments/schedule overview [UX]

- Read-only views for `myorgappts` and `myorgsched` routes per department /
  doctor.

### 4.6 Invite doctors / bulk import [Needs Backend]

- Document, don't build. This is the biggest missing onboarding feature.
  Frontend should prepare the placeholder page ("Coming soon: invite your
  existing staff") so we can slot it in.

---

## 5. Admin (Platform)

### 5.1 Doctor verification inbox [UX]

- `GET /user/admin/doctors/verifications?verification_status=pending` default.
- Tabs: Pending / Approved / Rejected / Revoked.
- Table columns: name, license number, country, submitted date, license
  issue/expiry.
- Search by name / license / email.

### 5.2 Verification detail [UX]

- `GET /user/admin/doctors/verifications/{doctor_id}`.
- Show everything from `VerificationInfo`, plus (when we add them):
  uploaded documents (Needs Backend), history (Needs Backend).
- Actions:
  - `POST .../approve`
  - `POST .../reject` (reason required — client-side validation: min 10
    chars).
  - `POST .../revoke` (reason required, only if currently approved).
- Confirmation modals for all three; revoke gets the strongest wording.

### 5.3 Audit trail [Needs Backend]

- Today only the latest `verified_by`, `verified_at`, `rejection_reason` are
  stored. Build a placeholder "History" tab; show "(not yet tracked)" rather
  than a fake history.

### 5.4 Organizations management [UX]

- CRUD over `/user/admin/organizations`.
- Manage that org's admins via `/user/admin/organizations/{org_id}/admins`.

### 5.5 Users search [UX]

- `GET /user/admin/users` — search by email/phone/IIN, see roles,
  impersonate? (Impersonation is [Needs Backend].)

### 5.6 Admin management [UX]

- `GET/POST/DELETE /user/admin/admins`.
- Warn strongly on admin creation ("this person can approve any doctor"). 2FA
  enforcement for admins is [Needs Backend].

---

## 6. Shared / Cross-cutting

### 6.1 In-app notification polling [Workaround]

Since backend has no push/email system:

- On app focus, and every 60s, poll:
  - `GET /user/doctor/verification` (if doctor).
  - `GET /user/me/appointments?since=<last_seen>` (if we can).
  - Unread chat counts.
- Show toasts on status changes ("You were approved", "New appointment",
  "License expires in 7 days").

### 6.2 Email / push notifications [Needs Backend]

- Explicitly out of scope for the frontend alone. Do not simulate with JS.

### 6.3 Global status banners [UX]

- Offline banner, maintenance banner, backend version mismatch banner.

### 6.4 Error handling & toast infrastructure [UX]

- Central interceptor converts Go-Kit errors (Herodot JSON) into user-friendly
  toasts.
- Map known domain errors: `ErrDocExists`, `ErrLicenseNumberMissing`,
  `ErrDocAlreadyApproved`, `ErrDocNotPending`, `ErrDocNotApproved`,
  `ErrRejectionReasonEmpty`, `ErrInvalidStatus`, `ErrUserExists`,
  `ErrInvalidPassword`, `ErrDepNotFound`, `ErrDocDepExists`, etc.

### 6.5 Accessibility & i18n [UX]

- Keyboard nav for all primary flows (booking, chat).
- English + Russian + Kazakh string tables; locale follows user profile.
- Time zones respected (backend returns UTC; display local).

### 6.6 Design system [UX]

- Extend `shared/ui/*` primitives (Button already exists). Add Input, Select,
  Modal, Toast, Tabs, Table, Form. Consistent tokens in `globals.css`.

### 6.7 Route guards [UX]

- `RequireRole` already exists; extend with `RequireApprovedDoctor` that
  checks verification status, not just role, so we can't accidentally show
  approved-only screens to pending doctors.

### 6.8 Telemetry hooks [UX]

- Log which screens pending/rejected doctors land on, which bypass attempts
  return 403 — feeds the backend roadmap.

---

## 7. Explicit "do not build in frontend" list

Copy for the PRs / code review: these must be solved on the backend. The
frontend can show placeholders but cannot enforce them.

1. **Doctor joining a department requires clinic approval** — backend must
   gate `POST /user/doctor/departments`.
2. **License auto-expiry revocation** — backend cron.
3. **Password reset, email verification, 2FA** — backend endpoints.
4. **Email/push notifications** — backend service.
5. **Audit trail of verification actions** — backend schema change.
6. **Admin separation of duties** — backend RBAC refinement.
7. **Dept-admin scoping check** — backend must verify the caller is actually
   a dept admin *for that department*, not just "any approved doctor".

Anything we "enforce" client-side from this list is theatre — treat UI
decoration as UX polish, not security.

---

## 8. Suggested delivery order

A rough milestone plan, assuming one or two FE engineers:

1. **M1 — Foundations:** 0.1 Login, 0.2 Signup, 0.3 Role routing,
   0.5 Session expiry, 6.4 Error toasts, 6.6 Design system basics.
2. **M2 — Patient happy path:** 1.1 Discover, 1.3 Book, 1.4 My appointments,
   1.5 Chats, 1.6 Profile.
3. **M3 — Doctor onboarding:** 2.1 Banner, 2.2 Become-a-doctor, 2.3 Resubmit
   workaround, 2.4 My verification, 6.1 Polling.
4. **M4 — Doctor operations:** 2.6 Departments, 2.7 Pause macro, 2.8 Schedule,
   2.9 Appointments, 2.10 Chats, 2.11 Profile, 1.2 Trust badge for patients.
5. **M5 — Admin:** 5.1 Inbox, 5.2 Detail & actions, 5.4 Orgs, 5.5 Users,
   5.6 Admin management.
6. **M6 — Clinic self-service:** 4.x Org admin, 3.x Dept admin, role switcher
   (0.4).
7. **M7 — Polish & placeholders:** 5.3 Audit placeholder, 4.6 Invite
   placeholder, 3.6 Join-requests placeholder, 6.5 a11y & i18n, 6.8 Telemetry.

Items tagged [Needs Backend] are called out in each milestone but not on its
critical path; build UI placeholders only.
