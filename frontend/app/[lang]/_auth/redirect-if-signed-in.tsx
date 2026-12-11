import { redirect } from "next/navigation";
import type { Locale } from "@/lib/i18n";
import { getCurrentUser } from "@/lib/session";

// Sends a signed-in user away from the sign-in and sign-up pages. It reads the session, so
// it must render inside a <Suspense> boundary.
export async function RedirectIfSignedIn({ locale }: { locale: Locale }) {
  if (await getCurrentUser(locale)) redirect(`/${locale}`);

  return null;
}
