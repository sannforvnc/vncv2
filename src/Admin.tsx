import Library from "./Library";
import Pricing from "./Pricing";
import { useEffect, useState } from "react";
import { api, categories, rp, type Product } from "./main";
type Check = {
  Service: string;
  Status: string;
  Checked: string | null;
  Guide: string;
};
function Environment({
  revision,
  providers,
}: {
  revision: unknown;
  providers: () => void;
}) {
  const [checks, setChecks] = useState<Check[]>([]),
    [status, setStatus] = useState(""),
    [reload, update] = useState(0);
  useEffect(() => {
    let current = true;
    setStatus("Memeriksa koneksi…");
    setChecks([]);
    api("admin/environment")
      .then((rows) => {
        if (current) {
          setChecks(rows);
          setStatus("");
        }
      })
      .catch(() => {
        if (current)
          setStatus("Pemeriksaan gagal. Periksa koneksi dan sesi admin.");
      });
    return () => {
      current = false;
    };
  }, [revision, reload]);
  return (
    <section className="panel">
      <small>Settings</small>
      <h2>Environment &amp; Integrations</h2>
      <p>
        Status per layanan berdasarkan pengujian terakhir. READY tidak berarti
        siap produksi. DNS dan TLS diperbarui tiap menit.
      </p>
      <div className="flex flex-wrap gap-2">
        <button
          className="outline"
          disabled={status === "Memeriksa koneksi…"}
          onClick={() => update((n) => n + 1)}
        >
          Periksa server &amp; domain
        </button>
        <button className="outline" onClick={providers}>
          Uji &amp; kelola akun provider
        </button>
      </div>
      <p role="status">{status}</p>
      <div className="grid gap-2 md:grid-cols-2">
        {checks.map((item) => (
          <details
            key={item.Service}
            className="rounded-xl border border-slate-500/30 p-3 break-words"
          >
            <summary className="cursor-pointer">
              <strong>{item.Service}</strong>
              <br />
              <small
                className={
                  item.Status === "READY"
                    ? "text-emerald-500"
                    : item.Status === "CONNECTION_FAILED"
                      ? "text-rose-500"
                      : "text-amber-500"
                }
              >
                {item.Status}
              </small>
            </summary>
            <p>{item.Guide}</p>
            <small>
              {item.Checked
                ? new Date(item.Checked).toLocaleString("id-ID")
                : "Belum diuji"}
            </small>
          </details>
        ))}
      </div>
      <h3>Tambah atau ganti kredensial</h3>
      <small>Konfigurasi aktif tetap digunakan jika validasi baru gagal.</small>
    </section>
  );
}
const tabs = {
  library: "J2ME · Game Library",
  rates: "Aturan referral",
  commissions: "Komisi",
  pricing: "Harga massal",
  monitor: "Kesehatan",
  domains: "Domain",
  email: "Antrean email",
  accounts: "Provider",
  capacity: "Alokasi",
  analytics: "Analitik sandbox",
  costs: "Laba transaksi",
  tickets: "Dukungan",
  products: "Produk & Harga",
  customers: "Pelanggan",
  levels: "Level reseller",
  orders: "Pesanan",
  coupon: "Voucher",
  settings: "Integrasi",
  logs: "Audit",
};
const initial: Product = {
  id: 0,
  version: 0,
  title: "",
  description: "",
  category: "Digital",
  cpu: 0,
  ram: 0,
  price: null,
  cost: null,
  floor_price: null,
  days: 30,
  stock: 0,
  status: "draft",
};
export function Admin({
  refresh,
  superadmin,
}: {
  refresh: () => Promise<void>;
  superadmin: boolean;
}) {
  const [tab, T] = useState("products"),
    [data, D] = useState<any[]>([]),
    [edit, A] = useState<Product>(),
    [note, N] = useState(""),
    [busy, B] = useState(false),
    [service, F] = useState("Fintar");
  async function load(path?: string, payload?: unknown) {
    B(true);
    N("");
    try {
      if (path) {
        await api("admin/" + path, payload);
        A(undefined);
        await refresh();
      }
      D(tab === "coupon" || tab === "pricing" ? [] : await api("admin/" + tab));
      if (path)
        N(
          (path === "settings" && service === "SMTP2GO") ||
            (path === "integration" &&
              (payload as any).action === "test" &&
              (payload as any).service === "SMTP2GO")
            ? "Email uji masuk antrean. Periksa status sebelum menggunakan layanan."
            : path === "integration" && (payload as any).action === "test"
              ? "Uji koneksi berhasil"
              : "Tersimpan",
        );
    } catch (e) {
      N((e as Error).message);
    } finally {
      B(false);
    }
  }
  useEffect(() => {
    D([]);
    load();
  }, [tab]);
  return (
    <>
      <h2>Admin Control Center</h2>
      <div className="flex flex-wrap gap-2">
        {Object.entries(tabs)
          .filter(
            ([key]) => superadmin || (key !== "email" && key !== "library"),
          )
          .map(([key, label]) => (
            <button
              key={key}
              disabled={busy}
              className={key === tab ? "primary" : "outline"}
              onClick={() => {
                D([]);
                T(key);
                A(undefined);
              }}
            >
              {label}
            </button>
          ))}
      </div>
      {busy ? "Memproses…" : note}
      {tab === "pricing" && <Pricing refresh={refresh} />}
      {tab === "products" &&
        (!edit ? (
          <>
            <button className="primary" onClick={() => A(initial)}>
              Tambah produk
            </button>
            {data.map((p: Product) => (
              <div className="flex flex-wrap gap-4" key={p.id}>
                <span className="mr-auto">
                  #{p.id} · {p.category} · {p.title} · {rp(p.price)} ·{" "}
                  {p.status}
                </span>
                <button onClick={() => A(p)}>Edit</button>
                <button
                  onClick={() => A({ ...p, id: 0, status: "draft", stock: 0 })}
                >
                  Duplikat
                </button>
              </div>
            ))}
          </>
        ) : (
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (
                confirm(
                  "Simpan " + edit.title + " seharga " + rp(edit.price) + "?",
                )
              )
                load("product", edit);
            }}
          >
            <div className="grid sm:grid-cols-3 gap-4">
              {Object.entries({
                title: "Nama",
                description: "Deskripsi",
                category: "Kategori",
                cpu: "vCPU",
                ram: "RAM GB",
                days: "Hari",
                stock: "Stok",
                price: "Harga IDR",
                cost: "Modal IDR",
                floor_price: "Harga minimum",
                status: "Status",
              }).map(([k, label]) => {
                const key = k as keyof Product;
                const options =
                  k === "category"
                    ? categories
                    : k === "status"
                      ? [
                          "draft",
                          "simulation",
                          "published",
                          "paused",
                          "archived",
                        ]
                      : null;
                const num = !["title", "description"].includes(k);
                return (
                  <label key={k}>
                    {label}
                    {options ? (
                      <select
                        value={edit[key] as string}
                        onChange={(e) => A({ ...edit, [k]: e.target.value })}
                      >
                        {options.map((o) => (
                          <option key={o}>{o}</option>
                        ))}
                      </select>
                    ) : (
                      <input
                        type={num ? "number" : "text"}
                        min={0}
                        required={
                          ![
                            "description",
                            "price",
                            "cost",
                            "floor_price",
                          ].includes(k)
                        }
                        value={edit[key] ?? ""}
                        onChange={(e) =>
                          A({
                            ...edit,
                            [k]: num
                              ? e.target.value
                                ? +e.target.value
                                : null
                              : e.target.value,
                          })
                        }
                      />
                    )}
                  </label>
                );
              })}
            </div>
            <p>
              Publikasi manual hanya untuk produk digital, resource resmi, dan
              lisensi resmi. Isi modal dan batas harga terlebih dahulu. Simulasi
              tampil publik tanpa checkout.
            </p>
            <button disabled={busy} className="primary">
              Tinjau & simpan
            </button>
            <button type="button" onClick={() => A(undefined)}>
              Batal
            </button>
          </form>
        ))}
      {tab === "coupon" && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            load("coupon", {
              code: f.get("code"),
              remaining: Number(f.get("remaining")),
              percent: Number(f.get("percent")),
              expires: new Date(String(f.get("expires"))).toISOString(),
            });
          }}
        >
          <input name="code" required placeholder="Kode" />
          <input
            type="number"
            required
            min="1"
            max="100"
            name="percent"
            placeholder="Diskon %"
          />
          <input
            type="number"
            required
            min="1"
            name="remaining"
            placeholder="Kuota"
          />
          <label>
            Kedaluwarsa
            <input type="datetime-local" name="expires" required />
          </label>
          <button className="primary" disabled={busy}>
            Buat voucher
          </button>
        </form>
      )}
      {tab === "settings" && superadmin && (
        <Environment
          revision={data}
          providers={() => {
            D([]);
            T("accounts");
          }}
        />
      )}
      {tab === "settings" && superadmin && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const f = e.currentTarget;
            load("settings", Object.fromEntries(new FormData(f)));
            f.reset();
            F("Fintar");
          }}
        >
          <select
            name="service"
            value={service}
            onChange={(e) => {
              e.target.form
                ?.querySelectorAll("input")
                .forEach((input) => (input.value = ""));
              F(e.target.value);
            }}
          >
            <option>Fintar</option>
            {[
              "DigitalOcean",
              "Civo",
              "Linode",
              "Vultr",
              "UpCloud",
              "AWS",
              "Alibaba Cloud",
              "Microsoft Azure",
            ].map((p) => (
              <option key={p}>{p}</option>
            ))}
            <option>SMTP2GO</option>
            <option>Cloudflare</option>
          </select>
          {service === "SMTP2GO" ? (
            <label>
              Alamat pengirim terverifikasi
              <input type="email" name="sender" required />
            </label>
          ) : service === "Cloudflare" ? null : service !== "Fintar" ? (
            <input name="account" placeholder="Nama akun" required />
          ) : (
            <input
              name="secret"
              type="password"
              required
              placeholder="Webhook secret"
            />
          )}
          {["AWS", "Alibaba Cloud", "Microsoft Azure"].includes(service) && (
            <>
              {service === "Microsoft Azure" ? (
                <>
                  <label>
                    Tenant ID
                    <input required name="tenant" />
                  </label>
                  <label>
                    Subscription ID
                    <input required name="subscription" />
                  </label>
                </>
              ) : (
                <label>
                  Region
                  <input
                    name="region"
                    required
                    placeholder={
                      service === "AWS" ? "us-east-1" : "ap-southeast-1"
                    }
                  />
                </label>
              )}
              <input
                name="secret"
                type="password"
                required
                autoComplete="off"
                placeholder={
                  service === "Microsoft Azure"
                    ? "Client secret"
                    : "Secret access key"
                }
              />
            </>
          )}
          <input
            type="password"
            required
            name="key"
            placeholder={
              service === "Microsoft Azure"
                ? "Client ID"
                : ["AWS", "Alibaba Cloud"].includes(service)
                  ? "Access key ID"
                  : "API key"
            }
            autoComplete="off"
          />
          <p>
            {service === "SMTP2GO"
              ? "Kirim pesan uji ke email Anda. Konfigurasi aktif setelah API menerima pesan."
              : service === "Fintar"
                ? "Hanya kunci test. Tanda tangan webhook diperiksa saat pembayaran diterima."
                : service === "Cloudflare"
                  ? "Gunakan token Zone Read untuk zeetasi.cloud. DNS tidak diubah."
                  : "Uji akses baca inventaris sesuai kemampuan provider."}
          </p>
          <button disabled={busy} className="primary">
            {service === "SMTP2GO"
              ? "Kirim uji & aktifkan"
              : "Uji API & simpan"}
          </button>
        </form>
      )}
      {tab === "rates" && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            load("rates", {
              scope: f.get("scope"),
              rate: Number(f.get("rate")),
              hold: Number(f.get("hold")),
              minimum: Number(f.get("minimum")),
            });
          }}
        >
          <p>
            Prioritas aturan: produk, kategori, semua. Tarif 0 menonaktifkan
            referral pada cakupan ini. Minimum berlaku per komisi.
          </p>
          <label>
            Cakupan: all, category:Digital atau product:ID
            <input name="scope" defaultValue="all" required />
          </label>
          <label>
            Komisi (%)
            <input type="number" min={0} max={100} required name="rate" />
          </label>
          <label>
            Masa tunggu (hari)
            <input type="number" min={0} max={365} required name="hold" />
          </label>
          <label>
            Minimum pencairan (IDR)
            <input type="number" min={0} required name="minimum" />
          </label>
          <button disabled={busy} className="primary">
            Simpan aturan
          </button>
        </form>
      )}
      {tab === "costs" && !busy && data.length > 0 && (
        <>
          <button
            className="outline"
            onClick={() => {
              const a = document.createElement("a");
              a.href = URL.createObjectURL(
                new Blob([JSON.stringify(data, null, 2)], {
                  type: "application/json",
                }),
              );
              a.download = "laba-sandbox.json";
              a.click();
              setTimeout(() => URL.revokeObjectURL(a.href), 1000);
            }}
          >
            Ekspor laporan JSON
          </button>
          <b>
            {data.some((r) => r.net == null)
              ? "Lengkapi biaya sebelum menghitung total laba"
              : "Total laba bersih " + rp(data.reduce((v, r) => v + r.net, 0))}
          </b>
        </>
      )}
      {tab === "capacity" && (
        <>
          <p>
            Uji internal DigitalOcean · sistem memilih akun yang memenuhi syarat
            berdasarkan prioritas, biaya, dan slot. Tidak membuat server.
          </p>
          <button className="outline" disabled={busy} onClick={() => load()}>
            Perbarui alokasi
          </button>
        </>
      )}
      {tab === "domains" && (
        <button className="outline" disabled={busy} onClick={() => load()}>
          Perbarui status · cache 60 detik
        </button>
      )}
      {tab === "library" && (
        <Library
          data={data}
          busy={busy}
          save={(payload) => load("library", payload)}
        />
      )}
      {tab !== "library" &&
        tab !== "products" &&
        data.map((row, i) => (
          <div
            key={row.service ? row.service + ":" + row.version : row.id || i}
            className="panel break-all"
          >
            {tab === "settings" && row.latest && row.paused != null ? (
              <>
                <strong>
                  {row.service} · v{row.version}
                </strong>
                <p>
                  {row.paused ? "Dijeda" : "Aktif"} ·{" "}
                  {row.service === "Fintar"
                    ? "Checkout sandbox baru"
                    : row.service === "Cloudflare"
                      ? "Validasi akses zona DNS"
                      : "Pengiriman notifikasi"}
                </p>
                <small>
                  Versi tersimpan{" "}
                  {new Date(row.created).toLocaleString("id-ID")}
                </small>
                <div className="flex flex-wrap gap-2">
                  {superadmin &&
                    [row.paused ? "resume" : "pause", "test"].map((action) => (
                      <button
                        className="outline"
                        disabled={busy}
                        key={action}
                        onClick={() =>
                          load("integration", {
                            service: row.service,
                            version: row.version,
                            action,
                          })
                        }
                      >
                        {action === "test"
                          ? row.service === "SMTP2GO"
                            ? "Kirim email uji"
                            : "Uji koneksi"
                          : row.paused
                            ? "Lanjutkan"
                            : "Jeda"}
                      </button>
                    ))}
                </div>
              </>
            ) : tab === "commissions" ? (
              <>
                <b>
                  {rp(row.amount)} · {row.state}
                </b>
                <p>{row.order_id}</p>
                <small>
                  Reseller {row.owner_id} · jatuh tempo{" "}
                  {new Date(row.available).toLocaleString("id-ID")}
                </small>
                {["pending", "approved"].includes(row.state) && (
                  <button
                    className="outline"
                    disabled={busy || Date.parse(row.available) > Date.now()}
                    onClick={() =>
                      load("commissions", {
                        order: row.order_id,
                        action: row.state === "pending" ? "approve" : "pay",
                      })
                    }
                  >
                    {row.state === "pending"
                      ? "Setujui"
                      : "Bayar ke saldo sandbox"}
                  </button>
                )}
              </>
            ) : tab === "rates" ? (
              <p>
                {row.scope} · {row.rate}% · {row.hold_days} hari · minimum{" "}
                {rp(row.minimum)}
              </p>
            ) : tab === "domains" ? (
              <>
                <b>
                  {row.Host} · {row.Service}
                </b>
                <p>
                  DNS: {row.DNS} · HTTPS: {row.HTTPS} · /api/health:{" "}
                  {row.Health}
                </p>
                <p>
                  Sertifikat berakhir:{" "}
                  {row.Expires
                    ? new Date(row.Expires).toLocaleString("id-ID")
                    : "Belum diketahui"}
                </p>
                <small>
                  Diperiksa: {new Date(row.Checked).toLocaleString("id-ID")}
                </small>
              </>
            ) : tab === "monitor" ? (
              <>
                <button
                  className="outline"
                  disabled={busy}
                  onClick={() => load()}
                >
                  Perbarui
                </button>
                <h2>Database · {row.database_us} µs</h2>
                <p>
                  {row.profiles} profil · {row.pending} pesanan tertunda ·{" "}
                  {row.review} perlu pemeriksaan
                </p>
                <p>
                  Provider bermasalah: {row.failures} · Email gagal: {row.dead}
                </p>
                <p>
                  Webhook terakhir:{" "}
                  {row.webhook
                    ? new Date(row.webhook).toLocaleString("id-ID")
                    : "Belum diterima"}
                </p>
                {["provider", "email", "checkout", "renewal"].map((w) => {
                  const worker = row.workers?.find(
                    (r: { worker: string }) => r.worker === w,
                  );
                  return (
                    <p key={w}>
                      {w}:{" "}
                      {worker
                        ? (worker.ok ? "Aktif" : "Periksa worker") +
                          " · " +
                          new Date(worker.heartbeat).toLocaleString("id-ID")
                        : "Belum ada sinyal"}
                    </p>
                  );
                })}
              </>
            ) : tab === "email" ? (
              <>
                <b>
                  #{row.id} · {row.testing ? "Pengujian SMTP" : "Notifikasi"} ·{" "}
                  {row.state === "accepted" ? "Diterima API" : row.state}
                </b>
                <p>
                  {new Date(row.created).toLocaleString("id-ID")} ·{" "}
                  {row.attempts} percobaan
                </p>
                {row.state === "uncertain" && (
                  <p>Verifikasi di SMTP2GO sebelum mengirim ulang.</p>
                )}
                {row.state === "dead" &&
                  (row.testing ? (
                    <p>Kirim ulang konfigurasi di Integrasi.</p>
                  ) : (
                    <button
                      disabled={busy}
                      onClick={() => load("email", { id: row.id })}
                    >
                      Coba lagi
                    </button>
                  ))}
              </>
            ) : tab === "capacity" ? (
              <>
                <b>
                  {row.service} ·{" "}
                  {row.region_filter || "Pilih wilayah di Provider"}
                </b>
                <p>
                  Slot uji: {row.available} tersedia · {row.reserved} ditahan
                </p>
                {!row.plans && <p>Daftar paket belum terverifikasi</p>}
                {row.holds?.map((h: any) => (
                  <div key={h.id}>
                    {h.region} · {h.plan} · {h.image} · hingga{" "}
                    {new Date(h.expires).toLocaleTimeString("id-ID")}
                    {superadmin && (
                      <button
                        disabled={busy}
                        onClick={() => load("capacity", { id: h.id })}
                      >
                        Lepas reservasi
                      </button>
                    )}
                  </div>
                ))}
                {row.plans
                  ?.filter((p: any) => p.Regions?.includes(row.region_filter))
                  .map((p: any) => (
                    <details key={p.Slug}>
                      <summary>
                        {p.Slug} · {p.VCPUs} vCPU · {p.Memory} MB · {p.Disk} GB
                      </summary>
                      <p>
                        {p.Transfer} TB · biaya API USD {p.price_monthly}/bulan
                      </p>
                      {superadmin && row.available > 0 && (
                        <form
                          onSubmit={(e) => {
                            e.preventDefault();
                            const image = new FormData(e.currentTarget).get(
                              "image",
                            );
                            load("capacity", {
                              id: crypto.randomUUID(),
                              region: row.region_filter,
                              plan: p.Slug,
                              image,
                            });
                          }}
                        >
                          <select name="image" required>
                            {row.images
                              ?.filter(
                                (i: any) =>
                                  i.Regions?.includes(row.region_filter) &&
                                  i.min_disk_size <= p.Disk,
                              )
                              .map((i: any) => (
                                <option key={i.Slug}>{i.Slug}</option>
                              ))}
                          </select>
                          <button className="outline" disabled={busy}>
                            Uji reservasi 5 menit
                          </button>
                        </form>
                      )}
                    </details>
                  ))}
              </>
            ) : tab === "accounts" ? (
              <>
                <b>
                  {row.service} {row.inventory.region}
                </b>
                <p>
                  {row.enabled ? "Aktif" : "Dijeda"} ·{" "}
                  {row.failure || "Sinkronisasi terakhir"} ·{" "}
                  {new Date(row.synced).toLocaleString("id-ID")}
                </p>
                {row.inventory.used != null && (
                  <p>{row.inventory.used} instance terdeteksi</p>
                )}
                {row.inventory.limit != null && (
                  <p>
                    Kuota {row.inventory.limit} · {row.inventory.slots} slot
                    tersisa
                  </p>
                )}
                {Object.entries(row.inventory.remaining ?? {}).map(([k, v]) => (
                  <p key={k}>
                    Sisa {k}: {String(v)}
                  </p>
                ))}
                {["credits", "cores", "memory", "storage"].map(
                  (k) =>
                    row.inventory[k] != null && (
                      <p key={k}>
                        {k === "credits" ? "Kredit" : "Batas " + k}:{" "}
                        {row.inventory[k]}
                      </p>
                    ),
                )}
                <small>
                  Snapshot API · kapasitas penjualan belum diverifikasi
                </small>
                {superadmin && (
                  <>
                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        const f = new FormData(e.currentTarget);
                        load("accounts", {
                          service: row.service,
                          priority: Number(f.get("priority")),
                          ...(f.has("region")
                            ? {
                                region: f.get("region"),
                                limit: Number(f.get("limit")),
                                safety: Number(f.get("safety")),
                              }
                            : {}),
                          enabled: f.has("enabled"),
                        });
                      }}
                    >
                      {row.service.startsWith("DigitalOcean:") && (
                        <>
                          <label>
                            Wilayah alokasi uji
                            <select
                              name="region"
                              defaultValue={row.region_filter}
                            >
                              <option value="">Nonaktif</option>
                              {Array.from(
                                new Set<string>(
                                  row.inventory.plans?.flatMap(
                                    (p: any) => p.Regions ?? [],
                                  ),
                                ),
                              ).map((region) => (
                                <option key={region}>{region}</option>
                              ))}
                            </select>
                          </label>
                          <label>
                            Batas reservasi
                            <input
                              name="limit"
                              type="number"
                              min="0"
                              defaultValue={row.allocation_limit}
                              required
                            />
                          </label>
                          <label>
                            Cadangan slot
                            <input
                              name="safety"
                              type="number"
                              min="0"
                              defaultValue={row.safety}
                              required
                            />
                          </label>
                        </>
                      )}
                      <label>
                        Prioritas
                        <input
                          type="number"
                          min={0}
                          max={10000}
                          name="priority"
                          defaultValue={row.priority}
                          required
                        />
                      </label>
                      <label>
                        Aktif
                        <input
                          type="checkbox"
                          name="enabled"
                          defaultChecked={row.enabled}
                        />
                      </label>
                      <button className="outline" disabled={busy}>
                        Simpan
                      </button>
                    </form>
                    {row.enabled && (
                      <button
                        disabled={busy}
                        onClick={() => load("sync", { service: row.service })}
                      >
                        Sinkronkan
                      </button>
                    )}
                  </>
                )}
              </>
            ) : tab === "tickets" ? (
              <>
                <p>
                  #{row.id} · {row.body}
                </p>
                {row.reply || (
                  <form
                    onSubmit={(e) => {
                      e.preventDefault();
                      load("tickets", {
                        ticket: row.id,
                        body: new FormData(e.currentTarget).get("body"),
                      });
                    }}
                  >
                    <input
                      name="body"
                      required
                      maxLength={1000}
                      placeholder="Balasan"
                    />
                    <button disabled={busy}>Jawab</button>
                  </form>
                )}
              </>
            ) : tab === "orders" ? (
              <>
                <b>
                  {row.title} · {rp(row.amount)}
                </b>
                <p>
                  {row.id} · {row.status} · {row.live ? "Live" : "Sandbox"}
                </p>
                {row.fulfillment && <p>Pengiriman: {row.fulfillment}</p>}
                {superadmin &&
                  !row.live &&
                  row.fulfillment === "sandbox" &&
                  ["Digital", "Cloud", "cPanel"].includes(row.category) && (
                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        const f = e.currentTarget;
                        const code = new FormData(f).get("code");
                        f.reset();
                        load("delivery", { order: row.id, code });
                      }}
                    >
                      <label>
                        Kode simulasi saja · tanpa kredensial atau lisensi asli
                        <input
                          name="code"
                          type="password"
                          autoComplete="off"
                          required
                          maxLength={256}
                          pattern="TEST-\S{4,}"
                          placeholder="TEST-…"
                        />
                      </label>
                      <button disabled={busy}>Kirim kode uji</button>
                    </form>
                  )}
                {row.status === "paid" &&
                  !row.live &&
                  row.kind === "purchase" && (
                    <button
                      disabled={busy}
                      onClick={() => {
                        if (confirm("Cabut simulasi dan kembalikan saldo uji?"))
                          load("refund", { order: row.id });
                      }}
                    >
                      Refund ke saldo uji
                    </button>
                  )}
              </>
            ) : tab === "costs" ? (
              <>
                <b>
                  {row.title} · {row.status}
                </b>
                <p>
                  {row.id} · {new Date(row.created).toLocaleDateString("id-ID")}
                </p>
                <p>
                  Penjualan {rp(row.amount)} · Modal {rp(row.cost)} · Komisi{" "}
                  {rp(row.commission)} · Refund {rp(row.refund)}
                </p>
                <p>
                  Biaya gateway tercatat:{" "}
                  {row.reported_fee == null
                    ? "Belum diketahui"
                    : rp(row.reported_fee)}
                </p>
                <strong>
                  {row.net == null
                    ? "Menunggu konfirmasi biaya"
                    : "Laba kotor " +
                      rp(row.gross) +
                      " · Bersih " +
                      rp(row.net) +
                      (row.margin == null
                        ? ""
                        : " · Margin " + row.margin + "%")}
                </strong>
                {superadmin && (
                  <details>
                    <summary>Konfirmasi biaya (IDR)</summary>
                    <form
                      key={row.version}
                      onSubmit={(e) => {
                        e.preventDefault();
                        const form = new FormData(e.currentTarget);
                        load("costs", {
                          order: row.id,
                          status: row.status,
                          version: row.version,
                          ...Object.fromEntries(
                            [...form.entries()].map(([k, v]) => [k, Number(v)]),
                          ),
                        });
                      }}
                    >
                      {Object.entries({
                        gateway: "Gateway aktual",
                        operations: "Operasional",
                        tax: "Pajak",
                        extra: "Tambahan",
                        recovered: "Modal dikembalikan provider",
                      }).map(([key, label]) => (
                        <label key={key}>
                          {label}
                          <input
                            required
                            name={key}
                            type="number"
                            min="0"
                            max={
                              key === "recovered"
                                ? row.status === "refunded"
                                  ? row.cost
                                  : 0
                                : 100000000000
                            }
                            defaultValue={
                              row[key] ??
                              (key === "gateway"
                                ? row.reported_fee
                                : key === "recovered" && row.status === "paid"
                                  ? 0
                                  : "") ??
                              ""
                            }
                          />
                        </label>
                      ))}
                      <button disabled={busy} className="primary">
                        Simpan biaya
                      </button>
                    </form>
                  </details>
                )}
              </>
            ) : tab === "analytics" ? (
              <>
                <b>
                  {row.title} · {row.sales} penjualan
                </b>
                <p>
                  Pendapatan {rp(row.revenue)} · Modal awal {rp(row.cost)} ·
                  Komisi {rp(row.commissions)} · Refund {rp(row.refunds)}
                </p>
                <p>
                  Kontribusi bersih:{" "}
                  {row.net == null
                    ? row.incomplete + " transaksi perlu konfirmasi biaya"
                    : rp(row.net)}
                </p>
              </>
            ) : tab === "levels" || tab === "customers" ? (
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  const val = new FormData(e.currentTarget).get("value");
                  load(
                    "level",
                    row.id
                      ? { id: row.id, level: val }
                      : { level: row.name, discount: Number(val) },
                  );
                }}
              >
                {row.id || row.name}{" "}
                {row.id && !row.applied ? (
                  "Belum mendaftar"
                ) : (
                  <>
                    <input
                      name="value"
                      required={!row.id}
                      type={row.id ? "text" : "number"}
                      placeholder={
                        row.id
                          ? "Regular / Silver / Gold / Platinum / Enterprise"
                          : "Diskon %"
                      }
                      defaultValue={row.level ?? row.discount}
                    />
                    <button disabled={busy}>Simpan</button>
                  </>
                )}
              </form>
            ) : (
              <pre className="whitespace-pre-wrap">
                {JSON.stringify(row, null, 2)}
              </pre>
            )}
          </div>
        ))}
    </>
  );
}
