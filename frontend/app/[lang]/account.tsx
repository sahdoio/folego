import Link from "next/link";
import type { Dictionary } from "@/lib/dictionaries";
import { interpolate, type Locale } from "@/lib/i18n";
import { getCurrentUser } from "@/lib/session";
import { SignOutButton } from "./sign-out-button";
import styles from "./ui.module.css";

type Props = {
  locale: Locale;
  home: Dictionary["home"];
  networkError: string;
};

// The signed-in user with a sign-out button, or the links to sign in and to sign up.
// It reads the session, so it must render inside a <Suspense> boundary.
export async function Account({ locale, home, networkError }: Props) {
  const user = await getCurrentUser(locale);

  if (!user) {
    return (
      <div className={styles.actions}>
        <Link className={styles.button} href={`/${locale}/sign-in`}>
          {home.signIn}
        </Link>
        <Link className={styles.buttonSecondary} href={`/${locale}/sign-up`}>
          {home.signUp}
        </Link>
      </div>
    );
  }

  return (
    <section className={styles.form} aria-live="polite">
      <h2 className={styles.heading}>{interpolate(home.greeting, { name: user.name })}</h2>
      <p className={styles.muted}>{interpolate(home.signedInAs, { email: user.email })}</p>
      <SignOutButton
        locale={locale}
        label={home.signOut}
        pendingLabel={home.signingOut}
        errorLabel={networkError}
      />
    </section>
  );
}
