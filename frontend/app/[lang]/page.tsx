import { Suspense } from "react";
import { notFound } from "next/navigation";
import { getDictionary } from "@/lib/dictionaries";
import { hasLocale } from "@/lib/i18n";
import { Account } from "./account";
import { ApiStatus } from "./api-status";
import styles from "./page.module.css";

export default async function Home({ params }: PageProps<"/[lang]">) {
  const { lang } = await params;
  if (!hasLocale(lang)) notFound();
  const dictionary = await getDictionary(lang);

  return (
    <main className={styles.page}>
      <h1 className={styles.title}>Fôlego</h1>
      <p className={styles.tagline}>{dictionary.home.tagline}</p>
      {/* Reads the session cookie, so it streams in after the static shell. */}
      <Suspense fallback={<p className={styles.status}>{dictionary.home.loading}</p>}>
        <Account locale={lang} home={dictionary.home} networkError={dictionary.auth.networkError} />
      </Suspense>
      <ApiStatus
        locale={lang}
        label={dictionary.home.apiLabel}
        labels={dictionary.home.apiStatus}
      />
    </main>
  );
}
