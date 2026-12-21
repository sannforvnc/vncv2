import { useEffect, useState } from "react";
import { api, categories, rp, type Product } from "./main";
type Change = { id: number; price: number; version: number };
type History = {
  id: number;
  product: number;
  title: string;
  version: number;
  previous: number | null;
  current_price: number | null;
  changed: string;
};
type Rule = {
  id: number;
  title: string;
  kind: string;
  amount: number;
  enabled: boolean;
  starts: string;
  ends: string;
};
export default function Pricing({ refresh }: { refresh: () => Promise<void> }) {
  const [products, P] = useState<Product[]>([]),
    [changes, C] = useState<Change[]>([]),
    [history, H] = useState<History[]>([]),
    [rules, R] = useState<Rule[]>([]),
    [category, K] = useState(""),
    [kind, T] = useState("promo"),
    [busy, B] = useState(false),
    [note, N] = useState("");
  async function load(path?: string, payload?: unknown) {
    B(true);
    N("");
    try {
      if (path) {
        await api("admin/" + path, payload);
        C([]);
        await refresh();
      }
      const [p, h, r] = await Promise.all(
        ["products", "history", "rules"].map((k) => api("admin/" + k)),
      );
      P(p);
      H(h);
      R(r);
      if (path) N("Tersimpan");
    } catch (e) {
      N((e as Error).message);
    } finally {
      B(false);
    }
  }
  useEffect(() => {
    load();
  }, []);
  const filter = products.filter(
    (p) => (!category || p.category === category) && p.price != null,
  );
  function preview(items: Change[]) {
    if (
      !Array.isArray(items) ||
      !items.length ||
      items.length > 500 ||
      new Set(items.map((i) => i.id)).size !== items.length
    )
      throw Error("Pilih 1–500 produk unik");
    C(
      items.map(({ id, price, version }) => {
        const product = products.find((p) => p.id === id);
        if (
          !product ||
          product.version !== version ||
          !Number.isSafeInteger(price) ||
          price < Math.max(1, product.floor_price || product.cost || 0) ||
          price > 100000000000
        )
          throw Error("Harga, ID atau versi tidak valid: " + id);
        return { id, price, version };
      }),
    );
    N("");
  }
  return (
    <section className="grid gap-4">
      <h2>Manajemen harga · IDR</h2>
      {busy ? "Memuat…" : note}
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const percent = Number(new FormData(e.currentTarget).get("percent"));
          try {
            preview(
              filter.map((p) => ({
                id: p.id,
                price: Math.round((p.price! * (100 + percent)) / 100),
                version: p.version,
              })),
            );
          } catch (e) {
            C([]);
            N((e as Error).message);
          }
        }}
      >
        <label>
          Kategori
          <select
            value={category}
            onChange={(e) => {
              K(e.target.value);
              C([]);
            }}
          >
            <option value="">Semua produk berharga</option>
            {categories.map((c) => (
              <option key={c}>{c}</option>
            ))}
          </select>
        </label>
        <label>
          Perubahan (%)
          <input
            type="number"
            required
            min="-99"
            max="1000"
            name="percent"
            onChange={() => C([])}
          />
        </label>
        <button disabled={busy} className="outline">
          Pratinjau harga
        </button>
      </form>
      <button
        disabled={busy}
        onClick={() => {
          const a = document.createElement("a");
          a.href = URL.createObjectURL(
            new Blob(
              [
                JSON.stringify(
                  filter.map(({ id, price, version }) => ({
                    id,
                    price,
                    version,
                  })),
                  null,
                  2,
                ),
              ],
              { type: "application/json" },
            ),
          );
          a.download = "zetacloud-prices.json";
          a.click();
          setTimeout(() => URL.revokeObjectURL(a.href), 1000);
        }}
      >
        Ekspor JSON
      </button>
      <label>
        Impor harga untuk ditinjau
        <input
          type="file"
          accept=".json"
          onChange={async (e) => {
            C([]);
            const f = e.target.files?.[0];
            if (!f) return;
            try {
              if (f.size > 65536) throw Error("Maksimal 64 KiB");
              preview(JSON.parse(await f.text()));
            } catch (e) {
              N((e as Error).message);
            }
          }}
        />
      </label>
      {changes.map((c) => {
        const p = products.find((p) => p.id === c.id)!;
        return (
          <div key={c.id}>
            {p.title} · {rp(p.price)} → {rp(c.price)}
            <p>
              Modal {p.cost == null ? "belum diisi" : rp(p.cost)} · margin kotor{" "}
              {p.cost == null
                ? "—"
                : (((c.price - p.cost) / c.price) * 100).toFixed(1) + "%"}
            </p>
          </div>
        );
      })}
      {changes.length > 0 && (
        <button
          className="primary"
          disabled={busy}
          onClick={() => load("prices", { changes })}
        >
          Simpan {changes.length} harga
        </button>
      )}
      <details>
        <summary>Riwayat harga</summary>
        {history.map((h) => (
          <div className="panel" key={h.id}>
            {h.title} · {new Date(h.changed).toLocaleString("id-ID")}
            <p>
              {rp(h.previous)} → {rp(h.current_price)}
            </p>
            {h.previous !== null && (
              <button
                onClick={() => {
                  try {
                    preview([
                      { id: h.product, price: h.previous!, version: h.version },
                    ]);
                  } catch (e) {
                    C([]);
                    N((e as Error).message);
                  }
                }}
              >
                Tinjau pemulihan
              </button>
            )}
          </div>
        ))}
      </details>
      <details>
        <summary>Promo dan penawaran khusus</summary>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            load("rules", {
              product: Number(f.get("product")),
              amount: Number(f.get("amount")),
              kind,
              customer: f.get("customer") || "",
              threshold: Number(f.get("threshold")),
              starts: new Date(String(f.get("starts"))).toISOString(),
              ends: new Date(String(f.get("ends"))).toISOString(),
            });
          }}
        >
          <p>
            Penawaran terendah yang berlaku dipakai sebelum voucher. Simulasi
            hanya menampilkan harga normal.
          </p>
          <label>
            Produk
            <select name="product" required>
              {filter.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.category} · {p.title}
                </option>
              ))}
            </select>
          </label>
          <select
            aria-label="Jenis penawaran"
            value={kind}
            onChange={(e) => T(e.target.value)}
          >
            <option value="promo">Promo</option>
            <option value="reseller">Reseller</option>
            <option value="customer">Pelanggan</option>
            <option value="loyalty">Pembelian berulang</option>
          </select>
          {kind === "customer" && (
            <input name="customer" placeholder="UUID pelanggan" required />
          )}
          {kind === "loyalty" && (
            <label>
              Minimum pembelian lunas sebelumnya
              <input type="number" required min={1} name="threshold" />
            </label>
          )}
          <label>
            Harga penawaran
            <input type="number" required min={1} name="amount" />
          </label>
          <label>
            Mulai
            <input type="datetime-local" name="starts" required />
          </label>
          <label>
            Berakhir
            <input type="datetime-local" name="ends" required />
          </label>
          <button disabled={busy} className="primary">
            Jadwalkan
          </button>
        </form>
        {rules.map((r) => (
          <div className="panel" key={r.id}>
            {r.title} · {r.kind} · {rp(r.amount)}
            <p>
              {new Date(r.starts).toLocaleString()} –{" "}
              {new Date(r.ends).toLocaleString()}
            </p>
            {r.enabled ? (
              <button
                disabled={busy}
                onClick={() => load("rules", { id: r.id })}
              >
                Nonaktifkan
              </button>
            ) : (
              "Nonaktif"
            )}
          </div>
        ))}
      </details>
    </section>
  );
}
