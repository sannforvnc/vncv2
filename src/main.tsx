import { Factor } from "./Factor";
import { Affiliate } from "./Affiliate";
import { Account } from "./Account";
import { createRoot } from "react-dom/client";
import { useState, useEffect, type ReactNode } from "react";
import { createClient, type SupabaseClient } from "@supabase/supabase-js";
import { motion, MotionConfig } from "framer-motion";
import {
  Sun,
  Moon,
  ArrowRight,
  Server,
  Gamepad2,
  Cloud,
  Globe,
  PanelsTopLeft,
  Boxes,
  X,
  Cpu,
  MemoryStick,
  ChevronDown,
  SlidersHorizontal,
  ArrowUpRight,
  Layers,
  Menu,
  Search,
} from "lucide-react";
import "@fontsource-variable/plus-jakarta-sans";
import "./base.css";
import "./style.css";
import { Art } from "./Art";
import { Admin } from "./Admin";
export const categories = [
  "VPS",
  "J2ME",
  "Cloud",
  "Hosting",
  "cPanel",
  "Digital",
];
const names = [
  "VPS Cloud",
  "Emulator J2ME",
  "Cloud Resource",
  "Web Hosting",
  "Lisensi cPanel",
  "Produk Digital",
];
const icons = [Server, Gamepad2, Cloud, Globe, PanelsTopLeft, Boxes];
export type Product = {
  id: number;
  title: string;
  category: string;
  description: string;
  price: number | null;
  status: string;
  stock: number;
  cpu: number;
  ram: number;
  days: number;
  version: number;
  cost?: number | null;
  floor_price?: number | null;
};
export const rp = (n: number | null) =>
  n === null ? "Kustom" : "Rp" + n.toLocaleString("id-ID");
let auth: SupabaseClient | undefined;
export async function api(path: string, data?: unknown) {
  const token = (await auth?.auth.getSession())?.data.session?.access_token;
  const res = await fetch("/api/" + path, {
    headers: {
      ...(data instanceof FormData
        ? {}
        : { "Content-Type": "application/json" }),
      ...(token && { Authorization: "Bearer " + token }),
    },
    method: data ? "POST" : "GET",
    body: data instanceof FormData ? data : JSON.stringify(data),
  });
  const factor = res.headers.get("X-Zeta-Factor");
  if (path === "me" && res.status === 401 && factor) return { factor };
  if (!res.ok) throw Error(await res.text());
  return res.json();
}
function App() {
  const [products, setProducts] = useState<Product[]>([]),
    [cat, C] = useState(0),
    [dialog, P] = useState(""),
    [factor, F] = useState(""),
    [item, I] = useState<Product>(),
    [light, L] = useState(localStorage.theme === "light"),
    [busy, B] = useState(false),
    [error, E] = useState(""),
    [menu, M] = useState(false),
    [sort, S] = useState("default"),
    [query, Q] = useState(""),
    [me, U] = useState<any>(),
    [ready, R] = useState(false);
  const page = factor ? "TOTP" : dialog;
  const Icon = icons[cat];
  async function run(fn: () => Promise<void>) {
    B(true);
    E("");
    try {
      await fn();
    } catch (e) {
      E((e as Error).message);
    } finally {
      B(false);
    }
  }
  function open(s: string) {
    M(false);
    E("");
    P(s);
  }
  async function refresh() {
    setProducts(
      await api(
        (await auth?.auth.getSession())?.data.session ? "offers" : "products",
      ),
    );
  }
  useEffect(() => {
    document.documentElement.classList.toggle("light", light);
    localStorage.theme = light ? "light" : "dark";
  }, [light]);
  useEffect(() => {
    run(async () => {
      await refresh();
      const conf = await api("config");
      if (conf.url && conf.key) {
        auth = createClient(conf.url, conf.key, { auth: { flowType: "pkce" } });
        R(true);
        auth.auth.onAuthStateChange((event, s) => {
          if (event === "PASSWORD_RECOVERY") open("Password baru");
          if (!s) {
            F("");
            U(null);
            run(refresh);
          } else
            setTimeout(
              () =>
                run(async () => {
                  const profile = await api("me");
                  if (profile.factor) {
                    U(null);
                    F(profile.factor);
                    setProducts(await api("products"));
                    return;
                  }
                  F("");
                  U(profile[0]);
                  await refresh();
                }),
              0,
            );
        });
      }
    });
  }, []);
  useEffect(() => {
    function esc(e: KeyboardEvent) {
      if (e.key === "Escape" && !factor) open("");
    }
    window.addEventListener("keydown", esc);
    return () => window.removeEventListener("keydown", esc);
  }, [factor]);
  function choose(i: number) {
    C(i);
    Q("");
    M(false);
    S("default");
  }
  const list = products
    .filter(
      (p) =>
        p.category === categories[cat] &&
        (p.title + " " + p.description)
          .toLowerCase()
          .includes(query.toLowerCase()),
    )
    .sort((a, b) =>
      sort === "default"
        ? 0
        : ((a.price ?? Infinity) - (b.price ?? Infinity)) *
          (sort === "asc" ? 1 : -1),
    );
  const account = () => open(me ? "Dashboard" : "Masuk");
  const admin = ["administrator", "superadmin"].includes(me?.role);
  const price = (p: Product) => p.price;
  let body: ReactNode;
  if (page === "TOTP")
    body = (
      <Factor
        client={auth!}
        challenge={factor}
        close={(verified) => {
          F("");
          open(
            verified ? (dialog === "Password baru" ? dialog : "Dashboard") : "",
          );
        }}
      />
    );
  else if (page === "Detail" && item)
    body = (
      <>
        <h2>{item.title}</h2>
        <p>
          {item.description}{" "}
          {item.cpu > 0 && item.cpu + " vCPU · " + item.ram + " GB RAM"}
        </p>
        <strong>
          {rp(price(item))} / {item.days} hari
        </strong>
        {item.status === "simulation" ? (
          <p>
            Harga simulasi peluncuran. Paket belum dijual. Spesifikasi dan
            ketersediaan masih perlu dikonfirmasi.
          </p>
        ) : !item.stock ? (
          <p>Stok habis</p>
        ) : !me ? (
          <button className="primary" onClick={account}>
            Masuk untuk memesan
          </button>
        ) : (
          <form
            onSubmit={(e) => {
              e.preventDefault();
              const f = new FormData(e.currentTarget);
              run(async () => {
                const o = await api("checkout", {
                  id: (sessionStorage[
                    me.id + ":" + item.id + ":" + item.version
                  ] ??= crypto.randomUUID()),
                  product: item.id,
                  version: item.version,
                  expected: item.price,
                  coupon: f.get("coupon"),
                  referral: String(f.get("referral") || "").trim(),
                  name: f.get("name"),
                });
                delete sessionStorage[
                  me.id + ":" + item.id + ":" + item.version
                ];
                location.assign(o.url);
              });
            }}
          >
            <label>
              Nama pembeli
              <input name="name" required maxLength={100} />
            </label>
            <label>
              Voucher
              <input name="coupon" />
            </label>
            <label>
              Kode referral (opsional)
              <input
                name="referral"
                maxLength={36}
                defaultValue={
                  new URLSearchParams(location.search).get("ref") || ""
                }
              />
            </label>
            <p>
              Mode uji Fintar. Pembayaran simulasi tidak mengaktifkan layanan.
            </p>
            <button disabled={busy} className="primary">
              Uji checkout QRIS
            </button>
          </form>
        )}
      </>
    );
  else if (page === "Reseller")
    body = (
      <>
        <h2>Program reseller</h2>
        <p>Dapatkan harga khusus sesuai level setelah pengajuan disetujui.</p>
        {!me ? (
          <button className="primary" onClick={account}>
            Masuk untuk mendaftar
          </button>
        ) : me.level ? (
          <>
            <strong>
              {me.level} · {me.discount || 0}%
            </strong>
            <Affiliate code={me.referral} />
          </>
        ) : me.applied ? (
          <strong>{me.level || "Menunggu persetujuan"}</strong>
        ) : (
          <button
            className="primary"
            disabled={busy}
            onClick={() =>
              run(async () => {
                await api("apply", {});
                U({ ...me, applied: true });
              })
            }
          >
            Ajukan pendaftaran
          </button>
        )}
      </>
    );
  else if (page === "Dashboard" && me)
    body = (
      <>
        <h2>Dashboard</h2>
        <p>
          {me.level && "Reseller " + me.level} · {me.role}
        </p>
        {admin && (
          <button className="primary" onClick={() => open("Admin")}>
            Admin Control Center
          </button>
        )}
        <button onClick={() => open("TOTP")}>Verifikasi dua langkah</button>
        <Account key={me.id} />
        <button
          onClick={() =>
            run(async () => {
              const result = await auth!.auth.signOut();
              if (result.error) throw result.error;
              open("");
            })
          }
        >
          Keluar
        </button>
      </>
    );
  else if (page === "Admin" && admin)
    body = <Admin refresh={refresh} superadmin={me.role === "superadmin"} />;
  else if (page === "Terkirim")
    body = <p>Periksa email Anda untuk tautan konfirmasi.</p>;
  else
    body = (
      <>
        <h2>{page}</h2>
        {!ready ? (
          <p>Autentikasi belum dikonfigurasi. Katalog tetap bisa dijelajahi.</p>
        ) : (
          <form
            onSubmit={(e) => {
              e.preventDefault();
              const f = new FormData(e.currentTarget),
                email = String(f.get("email")),
                password = String(f.get("password"));
              run(async () => {
                const a = auth!.auth;
                const { error } = await (page === "Daftar"
                  ? a.signUp({ email, password })
                  : page === "Lupa password"
                    ? a.resetPasswordForEmail(email)
                    : page === "Password baru"
                      ? a.updateUser({ password })
                      : a.signInWithPassword({ email, password }));
                if (error) throw error;
                open(
                  ["Daftar", "Lupa password"].includes(page) ? "Terkirim" : "",
                );
              });
            }}
          >
            {page !== "Password baru" && (
              <input name="email" type="email" placeholder="Email" required />
            )}
            {page !== "Lupa password" && (
              <input
                type="password"
                placeholder="Password"
                name="password"
                required
                minLength={8}
              />
            )}
            <button className="primary" disabled={busy}>
              {page}
            </button>
            {page === "Masuk" && (
              <>
                <button type="button" onClick={() => open("Lupa password")}>
                  Lupa password
                </button>
                {(["google", "github"] as const).map((provider) => (
                  <button
                    key={provider}
                    className="outline"
                    type="button"
                    onClick={() =>
                      run(async () => {
                        const { error } = await auth!.auth.signInWithOAuth({
                          provider,
                        });
                        if (error) throw error;
                      })
                    }
                  >
                    Masuk via {provider}
                  </button>
                ))}
              </>
            )}
          </form>
        )}
      </>
    );
  return (
    <MotionConfig reducedMotion="user">
      <header>
        <div className="wrap flex items-center gap-5">
          <a className="logo" href="#" onClick={() => choose(0)}>
            <svg width="36" height="36" viewBox="0 0 36 36">
              <path fill="#8978ff" d="M7 3H35L29 12H1Z" />
              <path fill="#6752ff" d="M21 12H29L14 25H6Z" />
              <path fill="#a29aff" d="M6 24H35L29 33H0Z" />
            </svg>
            ZetaCloud
          </a>
          <nav className={menu ? "show" : ""}>
            <a className="active" href="#market" onClick={() => M(false)}>
              Marketplace
            </a>
            <button onClick={() => open("Reseller")}>Reseller</button>
            <button onClick={() => open("Panduan")}>Panduan</button>
          </nav>
          <button
            className="ml-auto"
            aria-label="Ganti tema"
            onClick={() => L(!light)}
          >
            {light ? <Moon /> : <Sun size={20} />}
          </button>
          <button className="login" onClick={account}>
            {me ? "Dashboard" : "Masuk"}
          </button>
          {!me && (
            <button className="primary" onClick={() => open("Daftar")}>
              Daftar <ArrowUpRight size={17} />
            </button>
          )}
          <button className="mobile" aria-label="Menu" onClick={() => M(!menu)}>
            <Menu />
          </button>
        </div>
      </header>
      <main className="wrap">
        <section className="hero">
          <Art />
          <motion.div
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
          >
            <span className="badge">
              <Layers size={15} /> CLOUD MARKETPLACE
            </span>
            <h1>
              Infrastruktur cloud,
              <br />
              <em>satu tempat.</em>
            </h1>
            <p>
              Temukan VPS, emulator, hosting, dan layanan digital
              <br className="hidden md:block" /> untuk setiap kebutuhanmu.
            </p>
          </motion.div>
        </section>
        <div id="market" className="tabs">
          {names.map((n, i) => {
            const T = icons[i];
            return (
              <button
                key={n}
                className={cat === i ? "chosen" : ""}
                onClick={() => choose(i)}
              >
                <T size={20} />
                {n}
              </button>
            );
          })}
        </div>
        <div className="toolbar flex items-center gap-3 flex-wrap">
          <h2 className="mr-auto">
            {names[cat]} <small>{list.length} paket</small>
          </h2>
          <label className="search">
            <Search size={17} />
            <input
              placeholder="Cari paket..."
              value={query}
              onChange={(e) => Q(e.target.value)}
            />
          </label>
          <label className="sort">
            <SlidersHorizontal size={16} />
            <select
              aria-label="Urutkan"
              value={sort}
              onChange={(e) => S(e.target.value)}
            >
              <option value="default">Urutkan</option>
              <option value="asc">Termurah</option>
              <option value="desc">Termahal</option>
            </select>
            <ChevronDown size={15} />
          </label>
        </div>
        {!page && error && <p role="alert">{error}</p>}
        <motion.div
          className="grid gap-4 md:grid-cols-2 lg:grid-cols-3 pb-12"
          key={cat}
          initial={{ opacity: 0, y: 6 }}
          animate={{ opacity: 1, y: 0 }}
        >
          {list.map((p, i) => (
            <motion.article whileHover={{ y: -3 }} key={p.id} className="panel">
              <div className="flex items-center gap-3">
                <span className={"tile t" + (i % 3)}>
                  <Icon />
                </span>
                <b>{p.title}</b>
                <small className="ml-auto">
                  {p.status === "simulation"
                    ? "Simulasi"
                    : p.stock + " tersedia"}
                </small>
              </div>
              <div className="spec">
                {p.cpu > 0 ? (
                  <>
                    <Cpu size={17} />
                    {p.cpu} vCPU <MemoryStick className="ml-3" size={18} />
                    {p.ram} GB RAM
                  </>
                ) : (
                  p.description || names[cat]
                )}
              </div>
              <div className="flex items-center">
                <strong>{rp(price(p))}</strong>
                <small>
                  {p.price &&
                    (p.days === 30 ? " / bulan" : " / " + p.days + " hari")}
                </small>
                <button
                  className="detail ml-auto"
                  onClick={() => {
                    I(p);
                    open("Detail");
                  }}
                >
                  Detail <ArrowRight size={15} />
                </button>
              </div>
            </motion.article>
          ))}
        </motion.div>
        {!list.length && (
          <p>{busy ? "Memuat..." : "Tidak ada paket yang tersedia."}</p>
        )}
      </main>
      {page && (
        <div
          className="overlay"
          onMouseDown={(e) => {
            if (!factor && e.target === e.currentTarget) open("");
          }}
        >
          <motion.div
            role="dialog"
            aria-modal
            className={"panel dialog " + (page === "Admin" ? "wide" : "")}
            initial={{ scale: 0.96 }}
            animate={{ scale: 1 }}
          >
            {!factor && (
              <button
                className="close"
                aria-label="Tutup"
                onClick={() => open("")}
              >
                <X />
              </button>
            )}
            {page === "Panduan" ? (
              <>
                <h2>Panduan belanja</h2>
                <p>
                  Pilih kategori dan buka detail paket. Paket simulasi hanya
                  untuk referensi. Untuk paket tersedia, masuk dengan email
                  terverifikasi. Checkout QRIS masih dalam mode uji. Cek status
                  pesanan di Dashboard.
                </p>
              </>
            ) : (
              body
            )}
            {busy && <p>Memproses…</p>}
            {error && <p role="alert">{error}</p>}
          </motion.div>
        </div>
      )}
    </MotionConfig>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
