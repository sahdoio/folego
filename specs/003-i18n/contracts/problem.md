# Contract: translated problem responses

Every API error is `application/problem+json`:

```json
{
  "type": "about:blank",
  "title": "Unprocessable Entity",
  "status": 422,
  "code": "validation.failed",
  "detail": "Check the fields you entered.",
  "errors": { "email": ["Enter a valid email address."] }
}
```

- `code`: stable translation key — clients switch on it, never on `detail`.
- `detail` and `errors`: translated for the negotiated locale.
- `title`: the HTTP reason phrase (English, not translated).
- Headers: `Content-Language: en | pt-BR`, `Vary: Accept-Language`.

## Keys

The catalogs are the source of truth: `backend/internal/i18n/locales/en.json` and `pt-BR.json`
(same keys, enforced by a test).

| Code | English text |
|------|--------------|
| `validation.failed` | Check the fields you entered. |
| `auth.name_required` | Enter your name. |
| `auth.name_too_long` | Your name must be at most 120 characters. |
| `auth.email_invalid` | Enter a valid email address. |
| `auth.email_required` | Enter your email. |
| `auth.password_too_short` | Your password must be at least 8 characters. |
| `auth.password_required` | Enter your password. |
| `auth.password_confirmation_mismatch` | The confirmation does not match the password. |
| `auth.email_taken` | This email is already registered. |
| `auth.invalid_credentials` | Invalid email or password. |
| `auth.unauthenticated` | Not authenticated. |
| `http.unsupported_media_type` | Send the body as application/json. |
| `http.too_many_requests` | Too many attempts. Wait a moment and try again. |
| `http.not_found` | No route matches this path. |
| `http.internal_error` | Internal error. Try again. |
