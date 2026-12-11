"use client";

import { useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { logOut } from "@/lib/api";
import type { Locale } from "@/lib/i18n";
import styles from "./ui.module.css";

type Props = {
  locale: Locale;
  label: string;
  pendingLabel: string;
  errorLabel: string;
};

// DELETE /api/session, then re-render the page on the server, now signed out.
export function SignOutButton({ locale, label, pendingLabel, errorLabel }: Props) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [failed, setFailed] = useState(false);

  function signOut() {
    setFailed(false);
    startTransition(async () => {
      try {
        await logOut(locale);
        router.refresh();
      } catch {
        setFailed(true);
      }
    });
  }

  return (
    <>
      <button className={styles.buttonSecondary} type="button" onClick={signOut} disabled={pending}>
        {pending ? pendingLabel : label}
      </button>
      {failed && (
        <p className={styles.formError} role="alert">
          {errorLabel}
        </p>
      )}
    </>
  );
}
