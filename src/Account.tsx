import { useEffect, useState, lazy, Suspense } from "react";
import { api, rp } from "./main";
import { Wallet, Receipt, Headphones, Bell, RefreshCw } from "lucide-react";
const Console = lazy(() => import("./Console"));
const Player = lazy(() => import("./Player"));
type Order = {
  category: string;
  terminal: boolean;
  fulfillment?: string;
  live: boolean;
  id: string;
  title: string;
  amount: number;
  status: string;
  checkout?: string;
  number?: number;
  issued?: string;
  days?: number;
  expires?: string;
  revoked: boolean;
  renewal_price?: number;
  renewal_days: number;
  agreed_price?: number;
  agreed_days?: number;
};
type RecordItem = {
  body: string;
  reply?: string;
  id: number;
  amount: number;
  kind: string;
  created: string;
};
const sections = [
  ["Pesanan", Receipt],
  ["Saldo", Wallet],
  ["Tiket", Headphones],
  ["Notifikasi", Bell],
] as const;
const date = (s: string) => new Date(s).toLocaleString("id-ID");
export function Account() {
  const [claim, showClaim] = useState<{ id: string; code: string }>();
  const [ssh, SSH] = useState("");
  const [playing, Play] = useState("");
  const [tab, T] = useState(0),
    [orders, O] = useState<Order[]>([]),
    [balance, B] = useState<number>(),
    [records, R] = useState<RecordItem[]>([]),
    [busy, W] = useState(false),
    [error, E] = useState(""),
    [invoice, I] = useState<Order>();
  async function load(path?: string, payload?: unknown) {
    W(true);
    E("");
    try {
      if (path) await api(path, payload);
      const [wallet, orders, entries] = await Promise.all([
        api("wallet"),
        api("orders"),
        tab ? api(["", "ledger", "tickets", "notifications"][tab]) : [],
      ]);
      B(wallet[0].balance);
      O(orders);
      R(entries);
    } catch (e) {
      E((e as Error).message);
    } finally {
      W(false);
    }
  }
  useEffect(() => {
    showClaim(undefined);
    R([]);
    load();
  }, [tab]);
  if (ssh)
    return (
      <Suspense fallback={<p>Memuat…</p>}>
        <Console order={ssh} back={() => SSH("")} />
      </Suspense>
    );
  if (playing)
    return (
      <Suspense fallback={<p>Memuat…</p>}>
        <Player order={playing} back={() => Play("")} />
      </Suspense>
    );
  if (invoice)
    return (
      <section className="receipt">
        <h2>ZetaCloud · Invoice #{invoice.number}</h2>
        <p>
          {!invoice.live && "Sandbox · "}
          {date(invoice.issued!)}
        </p>
        <p>{invoice.id}</p>
        <hr />
        <b>{invoice.title}</b>
        {invoice.days && <p>{invoice.days} hari</p>}
        <strong>{rp(invoice.amount)}</strong>
        <p>
          {invoice.status}
          {!invoice.live && " · Simulasi, bukan bukti pembayaran riil."}
        </p>
        <div className="flex gap-4 print:hidden">
          <button onClick={() => I(undefined)}>Kembali</button>
          <button className="primary" onClick={() => window.print()}>
            Cetak / PDF
          </button>
        </div>
      </section>
    );
  return (
    <>
      <section className="panel flex justify-between">
        <div>
          <p>Saldo sandbox</p>
          <strong>{balance === undefined ? "—" : rp(balance)}</strong>
        </div>
        <button disabled={busy} onClick={() => load()} aria-label="Muat ulang">
          <RefreshCw size={18} />
        </button>
      </section>
      <div className="flex flex-wrap gap-2">
        {sections.map(([name, Icon], i) => (
          <button
            disabled={busy}
            key={name}
            className={tab === i ? "primary" : "outline"}
            onClick={() => {
              showClaim(undefined);
              R([]);
              T(i);
            }}
          >
            <Icon size={16} />
            {name}
          </button>
        ))}
      </div>
      {busy && <p>Memproses…</p>}
      {error && <p role="alert">{error}</p>}
      {tab === 0 &&
        orders.map((o) => (
          <article key={o.id} className="panel grid gap-3">
            <b>
              {o.title} · {rp(o.amount)}
            </b>
            <p>
              {o.status} · {o.live ? "VPS" : "Sandbox"}
            </p>
            {o.status === "pending" && o.checkout && (
              <a className="outline" href={o.checkout}>
                Bayar di Fintar (uji)
              </a>
            )}
            {o.terminal && (
              <button className="primary" onClick={() => SSH(o.id)}>
                Konsol SSH
              </button>
            )}
            {o.expires && (
              <p>
                {o.revoked
                  ? "Dicabut"
                  : (o.live ? "Berakhir: " : "Akhir simulasi: ") +
                    date(o.expires)}
              </p>
            )}
            {!!o.renewal_price && (
              <button
                className="primary"
                disabled={busy}
                onClick={async () => {
                  const key = "renew:" + o.id + ":" + o.expires;
                  if (
                    confirm("Gunakan saldo uji " + rp(o.renewal_price!) + "?")
                  )
                    await load("renew", {
                      order: o.id,
                      id: (sessionStorage[key] ??= crypto.randomUUID()),
                      price: o.renewal_price,
                    });
                }}
              >
                Perpanjang {o.renewal_days} hari · {rp(o.renewal_price)}
              </button>
            )}
            {!o.revoked && (o.agreed_price || o.renewal_price) && (
              <button
                className="outline"
                disabled={busy}
                onClick={async () => {
                  if (
                    !o.agreed_price &&
                    !confirm(
                      "Debit otomatis " +
                        rp(o.renewal_price!) +
                        " dari saldo uji setiap " +
                        o.renewal_days +
                        " hari, hingga 2 jam sebelum berakhir? Jika paket berubah atau saldo kurang, perpanjangan otomatis dihentikan.",
                    )
                  )
                    return;
                  await load("automatic", {
                    order: o.id,
                    enabled: !o.agreed_price,
                    price: o.renewal_price,
                    days: o.renewal_days,
                  });
                }}
              >
                {o.agreed_price
                  ? "Matikan perpanjangan otomatis · " +
                    rp(o.agreed_price) +
                    " / " +
                    o.agreed_days +
                    " hari"
                  : "Aktifkan perpanjangan otomatis"}
              </button>
            )}
            {o.category === "J2ME" &&
              o.status === "paid" &&
              o.expires &&
              !o.revoked &&
              Date.parse(o.expires) > Date.now() && (
                <button className="primary" onClick={() => Play(o.id)}>
                  Buka emulator
                </button>
              )}
            {claim?.id === o.id ? (
              <section>
                <p>Kode sandbox · simpan sebelum menutup</p>
                <code className="break-all">{claim.code}</code>
                <button onClick={() => showClaim(undefined)}>Tutup kode</button>
              </section>
            ) : o.fulfillment === "ready" &&
              o.expires &&
              Date.parse(o.expires) > Date.now() ? (
              <button
                disabled={busy}
                onClick={async () => {
                  if (
                    !confirm(
                      "Buka kode uji sekarang? Hanya dapat dibuka sekali.",
                    )
                  )
                    return;
                  W(true);
                  E("");
                  try {
                    const result = await api("claim", { order: o.id });
                    showClaim({ id: o.id, code: result.code });
                    O((list) =>
                      list.map((row) =>
                        row.id === o.id
                          ? { ...row, fulfillment: "claimed" }
                          : row,
                      ),
                    );
                  } catch (e) {
                    E((e as Error).message);
                  } finally {
                    W(false);
                  }
                }}
              >
                Buka kode uji sekali
              </button>
            ) : (
              o.fulfillment === "claimed" && <p>Kode uji sudah dibuka</p>
            )}
            {o.number && (
              <button onClick={() => I(o)}>Invoice #{o.number}</button>
            )}
          </article>
        ))}
      {tab === 1 && (
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            W(true);
            E("");
            try {
              const res = await api("checkout", {
                name: f.get("name"),
                topup: Number(f.get("amount")),
                id: crypto.randomUUID(),
              });
              location.assign(res.url);
            } catch (e) {
              E((e as Error).message);
            } finally {
              W(false);
            }
          }}
        >
          <label>
            Nama
            <input name="name" required maxLength={100} />
          </label>
          <label>
            Nominal uji (Rp10.000 – Rp10.000.000)
            <input
              name="amount"
              type="number"
              min={10000}
              max={10000000}
              required
            />
          </label>
          <button className="primary" disabled={busy}>
            Top up QRIS sandbox
          </button>
        </form>
      )}
      {tab === 2 && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const f = e.currentTarget;
            load("tickets", { body: new FormData(f).get("body") });
            f.reset();
          }}
        >
          <label>
            Pesan dukungan
            <input name="body" maxLength={1000} required pattern=".*\S.*" />
          </label>
          <button className="primary" disabled={busy}>
            Kirim tiket
          </button>
        </form>
      )}
      {records.map((r, i) => (
        <section className="panel break-words" key={i}>
          {tab === 1 ? r.kind + " · " + rp(r.amount) : r.body}
          <p>{tab === 2 ? r.reply || "Menunggu jawaban" : date(r.created)}</p>
        </section>
      ))}
      {!error && !busy && !(tab ? records : orders).length && (
        <p>Belum ada data.</p>
      )}
    </>
  );
}
