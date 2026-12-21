import { useEffect, useState } from "react";
import { api, rp } from "./main";
type Commission = {
  title: string;
  sale: number;
  amount: number;
  state: string;
  available: string;
  created: string;
};
export function Affiliate({ code }: { code: string }) {
  const [items, D] = useState<Commission[]>(),
    [note, N] = useState("");
  const link = location.origin + "/?ref=" + code;
  useEffect(() => {
    api("affiliate")
      .then(D)
      .catch((e) => N(e.message));
  }, [code]);
  return (
    <>
      <label>
        Kode referral
        <input readOnly value={code} />
      </label>
      <label>
        Tautan referral
        <input readOnly value={link} />
      </label>
      <button
        className="outline"
        onClick={async () => {
          try {
            await navigator.clipboard.writeText(link);
            N("Tautan disalin");
          } catch {
            N("Salin tautan secara manual");
          }
        }}
      >
        Salin tautan referral
      </button>
      <p>{note}</p>
      {items ? (
        <>
          <h2>Komisi sandbox</h2>
          <p>
            {items.length} transaksi · bruto dibayar{" "}
            {rp(
              items
                .filter((c) => c.state === "paid")
                .reduce((n, c) => c.amount + n, 0),
            )}
            . Koreksi refund dapat dilihat pada riwayat saldo.
          </p>
          {items.map((c, i) => (
            <article key={i} className="panel">
              <b>
                {c.title} · {rp(c.sale)}
              </b>
              <p>
                Komisi {rp(c.amount)} · {c.state}
              </p>
              <small>
                Jatuh tempo {new Date(c.available).toLocaleString("id-ID")}
              </small>
            </article>
          ))}
        </>
      ) : (
        !note && <p>Memuat riwayat…</p>
      )}
    </>
  );
}
