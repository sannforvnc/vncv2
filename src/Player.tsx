import { useEffect, useRef, useState } from "react";
import RFB from "@novnc/novnc";
import { api } from "./main";
type Game = {
  id: string;
  title: string;
  owner_id: string;
  category: string;
  version: string;
  bytes: number;
  online: boolean;
  instructions: string;
  description: string;
  compatibility: string;
  cover: string;
};
const keys: Record<string, number> = {
  Menu: 113,
  "↑": 65362,
  Back: 119,
  "←": 65361,
  OK: 65293,
  "→": 65363,
  "*": 101,
  "↓": 65364,
  "#": 114,
};
const defaults = [...Object.keys(keys), ..."123456789*0#".split("")];
export default function Player({
  order,
  back,
}: {
  order: string;
  back: () => void;
}) {
  const [layout, setLayout] = useState(defaults);
  const [savedLayout, savedMessage] = useState("");
  const [games, G] = useState<Game[]>([]),
    [game, P] = useState(""),
    [status, S] = useState("Offline"),
    [error, E] = useState(""),
    [busy, B] = useState(false),
    [opacity, A] = useState(95),
    [size, Z] = useState(42),
    [flip, F] = useState(false);
  const selected = games.find((g) => g.id === game);
  const layoutKey = "layout:" + selected?.owner_id + ":" + game;
  const screen = useRef<HTMLDivElement>(null),
    box = useRef<HTMLDivElement>(null),
    rfb = useRef<RFB | null>(null),
    touches = useRef(new Map<number, number>()),
    alive = useRef(true);
  function release(pointer: number) {
    const m = touches.current,
      key = m.get(pointer);
    if (key === undefined) return;
    m.delete(pointer);
    if (!Array.from(m.values()).includes(key))
      rfb.current?.sendKey(key, null, false);
  }
  function clear() {
    for (const id of touches.current.keys()) release(id);
  }
  function disconnect() {
    clear();
    const old = rfb.current;
    rfb.current = null;
    old?.disconnect();
    S("Offline");
  }
  async function action(fn: () => Promise<void>) {
    B(true);
    E("");
    try {
      await fn();
    } catch (e) {
      E((e as Error).message);
      S("Periksa sesi");
    } finally {
      B(false);
    }
  }
  async function list() {
    const games: Game[] = await api("games?order=" + encodeURIComponent(order));
    G(games);
    P(games[0]?.id || "");
  }
  useEffect(() => {
    alive.current = true;
    action(list);
    window.addEventListener("blur", clear);
    document.addEventListener("visibilitychange", clear);
    return () => {
      alive.current = false;
      disconnect();
      window.removeEventListener("blur", clear);
      document.removeEventListener("visibilitychange", clear);
    };
  }, []);
  useEffect(() => {
    if (!game) return;
    setLayout(defaults);
    savedMessage("");
    const saved = localStorage.getItem(layoutKey);
    if (saved) {
      try {
        const { opacity, size, flip, layout } = JSON.parse(saved);
        if (
          Array.isArray(layout) &&
          layout.length === defaults.length &&
          layout.every((k) => defaults.includes(k))
        )
          setLayout(layout);
        A(opacity);
        Z(size);
        F(flip);
      } catch {
        E("Tata letak tidak valid");
      }
    } else {
      A(95);
      Z(42);
      F(false);
    }
  }, [game]);
  async function connect(start: boolean) {
    disconnect();
    if (start) await api("play", { action: "start", order, game });
    if (!alive.current) return;
    await api("play", { action: "connect", order });
    if (!screen.current) return;
    S("Menghubungkan…");
    const socket = new RFB(
      screen.current,
      (location.protocol === "https:" ? "wss" : "ws") +
        "://" +
        location.host +
        "/api/display",
      { wsProtocols: ["binary"] },
    );
    rfb.current = socket;
    socket.scaleViewport = true;
    socket.addEventListener("connect", () => {
      if (rfb.current === socket) S("Terhubung");
    });
    socket.addEventListener("disconnect", () => {
      if (rfb.current === socket) {
        touches.current.clear();
        rfb.current = null;
        S("Terputus");
      }
    });
  }
  const button = (label: string, index: number) => {
    const code = keys[label] ?? label.charCodeAt(0);
    return (
      <button
        type="button"
        key={index}
        disabled={status !== "Terhubung"}
        onPointerDown={(e) => {
          e.preventDefault();
          if (touches.current.has(e.pointerId) || !rfb.current) return;
          if (
            e.currentTarget.hasPointerCapture(e.pointerId) === false &&
            e.isTrusted
          )
            e.currentTarget.setPointerCapture(e.pointerId);
          if (!Array.from(touches.current.values()).includes(code))
            rfb.current.sendKey(code, null, true);
          touches.current.set(e.pointerId, code);
          navigator.vibrate?.(8);
        }}
        onPointerUp={(e) => release(e.pointerId)}
        onPointerCancel={clear}
        onLostPointerCapture={(e) => release(e.pointerId)}
        onClick={(e) => {
          if (e.detail === 0) rfb.current?.sendKey(code, null);
        }}
      >
        {label}
      </button>
    );
  };
  return (
    <section className="grid gap-3">
      <button onClick={back}>Kembali ke pesanan</button>
      <h2>Game Library</h2>
      {!busy && !games.length && (
        <p>Belum ada game yang dipublikasikan untuk paket ini.</p>
      )}
      {selected && (
        <article className="panel grid gap-2">
          {selected.cover && (
            <img
              referrerPolicy="no-referrer"
              className="w-24 rounded-xl"
              alt=""
              src={selected.cover}
            />
          )}
          <strong>
            {selected.title} · {selected.version}
          </strong>
          <small>
            {selected.category} · {Math.ceil(selected.bytes / 1024)} KiB ·{" "}
            {selected.online ? "Memerlukan jaringan" : "Offline"}
          </small>
          <p>{selected.description}</p>
          <p>FreeJ2ME · {selected.compatibility}</p>
          <p>Kontrol: {selected.instructions}</p>
        </article>
      )}
      {games.length > 0 && (
        <select
          aria-label="Game"
          value={game}
          onChange={(e) => {
            disconnect();
            P(e.target.value);
          }}
        >
          {games.map((g) => (
            <option key={g.id} value={g.id}>
              {g.title} · {g.version}
            </option>
          ))}
        </select>
      )}
      <div className="flex flex-wrap gap-3">
        {game && (
          <button
            className="primary"
            disabled={busy}
            onClick={() => action(() => connect(true))}
          >
            Play / restart
          </button>
        )}
        <button disabled={busy} onClick={() => action(() => connect(false))}>
          Hubungkan ulang
        </button>
        <button
          disabled={busy}
          onClick={() =>
            action(async () => {
              await api("play", { action: "stop", order });
              disconnect();
            })
          }
        >
          Hentikan
        </button>
      </div>
      {busy && <p>Memproses…</p>}
      {error && <p role="alert">{error}</p>}
      <div ref={box} className="console">
        <div>
          <div ref={screen} className="screen" />
          <div className="flex justify-center gap-3 py-2">
            <small>{status}</small>
            <button
              onClick={() =>
                action(async () => {
                  if (document.fullscreenElement)
                    await document.exitFullscreen();
                  else await box.current!.requestFullscreen();
                })
              }
            >
              Layar penuh
            </button>
            {status === "Terhubung" && (
              <button
                onClick={() => {
                  const canvas = screen.current?.querySelector("canvas");
                  if (!canvas) return;
                  const a = document.createElement("a");
                  a.href = canvas.toDataURL();
                  a.download = "ZetaCloud.png";
                  a.click();
                }}
              >
                Foto
              </button>
            )}
          </div>
        </div>
        <div
          className="pads"
          style={{
            opacity: opacity / 100,
            flexDirection: flip ? "row-reverse" : "row",
          }}
        >
          <div style={{ gridAutoRows: size }}>
            {layout.slice(0, 9).map(button)}
          </div>
          <div style={{ gridAutoRows: size }}>
            {layout.slice(9).map(button)}
          </div>
        </div>
      </div>
      {game && (
        <details>
          <summary>Atur kontrol</summary>
          <p>
            Seret untuk bertukar posisi. Pilih tombol untuk mengubah fungsi.
            Menu dan Back adalah soft key kiri dan kanan.
          </p>
          <div className="grid grid-cols-3 gap-1">
            {layout.map((label, i) => (
              <div key={i} className="flex items-center" data-slot={i}>
                <button
                  className="touch-none cursor-grab p-2"
                  aria-label={"Pindah " + label}
                  onPointerDown={(e) =>
                    e.currentTarget.setPointerCapture(e.pointerId)
                  }
                  onPointerUp={(e) => {
                    const slot = document
                      .elementFromPoint(e.clientX, e.clientY)
                      ?.closest("[data-slot]")
                      ?.getAttribute("data-slot");
                    if (!slot) return;
                    const next = [...layout];
                    next[i] = layout[+slot];
                    next[+slot] = label;
                    clear();
                    setLayout(next);
                    savedMessage("");
                  }}
                >
                  ⠿
                </button>
                <select
                  aria-label={"Fungsi " + (i + 1)}
                  value={label}
                  onChange={(e) => {
                    clear();
                    setLayout(
                      layout.map((k, j) => (i === j ? e.target.value : k)),
                    );
                    savedMessage("");
                  }}
                >
                  {Array.from(new Set(defaults)).map((k) => (
                    <option key={k}>{k}</option>
                  ))}
                </select>
              </div>
            ))}
          </div>
          <button
            onClick={() => {
              clear();
              setLayout(defaults);
              savedMessage("");
            }}
          >
            Pulihkan tombol
          </button>
          <label>
            Tinggi tombol
            <input
              type="range"
              min={36}
              max={58}
              value={size}
              onChange={(e) => Z(+e.target.value)}
            />
          </label>
          <label>
            Opasitas
            <input
              type="range"
              min={35}
              max={100}
              value={opacity}
              onChange={(e) => A(+e.target.value)}
            />
          </label>
          <button
            className="outline"
            onClick={() => {
              clear();
              F(!flip);
            }}
          >
            Tukar posisi
          </button>
          <button
            className="primary"
            onClick={() => {
              try {
                localStorage.setItem(
                  layoutKey,
                  JSON.stringify({ size, opacity, flip, layout }),
                );
                savedMessage("Tersimpan di perangkat ini");
              } catch {
                savedMessage("Tidak dapat menyimpan tata letak");
              }
            }}
          >
            Simpan tata letak
          </button>
          <p role="status">{savedLayout}</p>
        </details>
      )}
    </section>
  );
}
