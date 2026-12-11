// Server-side read of the signed-in user. It forwards the browser's session cookie to the
// Go API directly (API_URL), so Server Components know who is signed in. It reads the
// request (cookies), so callers must sit inside a <Suspense> boundary (Cache Components).
// next/headers only works on the server, so importing this from a Client Component fails.
import { cookies } from "next/headers";
import type { User } from "./api";
import type { Locale } from "./i18n";

// The cookie the API sets on sign-in (spec 001 contract).
const sessionCookie = "FOLEGOSID";
const apiURL = process.env.API_URL ?? "http://localhost:8090";

// Returns the signed-in user, or null for a visitor, an expired session or an unreachable API.
export async function getCurrentUser(locale: Locale): Promise<User | null> {
  const token = (await cookies()).get(sessionCookie)?.value;
  if (!token) return null;

  try {
    const response = await fetch(`${apiURL}/api/session`, {
      headers: { Cookie: `${sessionCookie}=${token}`, "Accept-Language": locale },
      cache: "no-store",
    });
    if (!response.ok) return null;
    const body: { user: User } = await response.json();

    return body.user;
  } catch (error) {
    console.error("session lookup failed", error);
    return null;
  }
}
