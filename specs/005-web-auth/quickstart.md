# Quickstart: Web auth screens

```bash
make go          # infra, migrations, demo account, API on :8090 and web app on :3030
```

Run each step in `/en` and again in `/pt-BR` (texts and API messages change language).

1. Open <http://localhost:3030/en>: the tagline and two links, "Sign in" and "Create account".
2. **Create account** with an empty form: each field shows its message; with a new email and valid
   data: you land on `/en` with "Hello, <name>" and your email.
3. Reload: still signed in. Open `/en/sign-in`: you are sent back to `/en`.
4. **Sign out**: the signed-out home is back. Reload: still signed out.
5. **Create account** again with the same email: "This email is already registered."
6. **Sign in** with `demo@folego.app` and a wrong password: "Invalid email or password."
   Then with `folego123`: greeted as "Demo Account".
7. Six wrong sign-ins within a minute: the rate-limit message.
8. Stop the API (`Ctrl+C` on `make dev`, then `make web`) and submit a form: "Something went wrong.
   Try again."; the home page shows the signed-out state.
