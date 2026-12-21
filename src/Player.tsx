import { useEffect, useRef, useState } from "react";
import RFB from "@novnc/novnc";
import { api } from "./main";
type Game = { id: string; title: string };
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
const digits = "123456789*0#".split("");
export default function Player({
  order,
  back,
}: {
  order: string;
  back: () => void;
}) {
  const [games, G] = useState<Game[]>([]),
    [game, P] = useState(""),
    [status, S] = useState("Offline"),
    [error, E] = useState(""),
    [busy, B] = useState(false),
    [opacity, A] = useState(95),
    [size, Z] = useState(42),
    [flip, F] = useState(false);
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
    const games: Game[] = await api("games");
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
    const saved = localStorage.getItem("layout:" + game);
    if (saved) {
      try {
        const { opacity, size, flip } = JSON.parse(saved);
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
  const button = (label: string) => {
    const code = keys[label] ?? label.charCodeAt(0);
    return (
      <button
        type="button"
        key={label}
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
      <details>
        <summary>Unggah game J2ME</summary>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const f = e.currentTarget;
            action(async () => {
              await api("games", new FormData(f));
              f.reset();
              await list();
            });
          }}
        >
          <label>
            Nama
            <input name="title" required maxLength={100} />
          </label>
          <label>
            JAR · maks. 4 MB
            <input type="file" name="jar" accept=".jar" required />
          </label>
          <label>
            JAD opsional · metadata
            <input type="file" name="jad" accept=".jad" />
          </label>
          <button disabled={busy} className="primary">
            Simpan game
          </button>
        </form>
      </details>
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
              {g.title}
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
            Mulai / restart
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
            {Object.keys(keys).map(button)}
          </div>
          <div style={{ gridAutoRows: size }}>{digits.map(button)}</div>
        </div>
      </div>
      {game && (
        <details>
          <summary>Atur kontrol</summary>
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
            onClick={() =>
              localStorage.setItem(
                "layout:" + game,
                JSON.stringify({ size, opacity, flip }),
              )
            }
          >
            Simpan tata letak
          </button>
        </details>
      )}
    </section>
  );
}
