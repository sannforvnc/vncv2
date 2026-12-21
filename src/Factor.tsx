import { useState } from "react";
import type { SupabaseClient } from "@supabase/supabase-js";

export function Factor({
  client,
  challenge,
  close,
}: {
  client: SupabaseClient;
  challenge: string;
  close: (verified: boolean) => void;
}) {
  const [setup, setSetup] = useState<{ id: string; qr: string }>();
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const mfa = client.auth.mfa;
  async function run(action: () => Promise<void>) {
    setBusy(true);
    setMessage("");
    try {
      await action();
    } catch (e) {
      setMessage((e as Error).message);
    } finally {
      setBusy(false);
    }
  }
  return (
    <>
      <h2>Verifikasi dua langkah</h2>
      {challenge === "unsupported" ? (
        <p>Faktor ini belum didukung. Hubungi dukungan akun.</p>
      ) : setup || challenge ? (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const code = String(new FormData(e.currentTarget).get("code"));
            e.currentTarget.reset();
            run(async () => {
              const { error } = await mfa.challengeAndVerify({
                factorId: challenge || setup!.id,
                code,
              });
              if (error) throw error;
              close(true);
            });
          }}
        >
          {setup && (
            <>
              <p>
                Pindai kode dengan aplikasi autentikator. Jangan bagikan kode QR
                ini.
              </p>
              <img
                width="220"
                className="bg-white mx-auto"
                alt="QR autentikator"
                src={setup.qr}
              />
            </>
          )}
          <label>
            Kode autentikator
            <input
              name="code"
              inputMode="numeric"
              autoComplete="one-time-code"
              required
              pattern="[0-9]{6}"
              maxLength={6}
            />
          </label>
          <button disabled={busy} className="primary">
            Verifikasi kode
          </button>
        </form>
      ) : (
        <button
          disabled={busy}
          className="primary"
          onClick={() =>
            run(async () => {
              const { data, error } = await mfa.enroll({
                factorType: "totp",
                issuer: "ZetaCloud",
              });
              if (error) throw error;
              setSetup({ id: data.id, qr: data.totp.qr_code });
            })
          }
        >
          Hubungkan autentikator
        </button>
      )}
      {challenge && (
        <button
          disabled={busy}
          onClick={() =>
            run(async () => {
              const { error } = await client.auth.signOut();
              if (error) throw error;
              close(false);
            })
          }
        >
          Keluar
        </button>
      )}
      {busy && <p>Memproses…</p>}
      {message && <p role="alert">{message}</p>}
    </>
  );
}
