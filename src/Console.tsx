import { useEffect, useRef, useState } from "react";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import "@xterm/xterm/css/xterm.css";
import { api } from "./main";

function Shell({ order }: { order: string }) {
  const host = useRef<HTMLDivElement>(null),
    socket = useRef<WebSocket | null>(null);
  const term = useRef<Terminal | null>(null),
    live = useRef(false);
  const ready = useRef(false);
  const [copyTip, tip] = useState("");
  const [status, S] = useState("Terputus");
  const connecting = status === "Menghubungkan…",
    connected = status === "SSH terhubung";
  useEffect(() => {
    live.current = true;
    const t = new Terminal({
      fontSize: 13,
      scrollback: 2000,
      theme: { background: "#090c15" },
    });
    term.current = t;
    t.attachCustomKeyEventHandler((e) => {
      if (e.ctrlKey && e.shiftKey && e.code === "KeyC" && t.hasSelection()) {
        if (e.type === "keydown") {
          e.preventDefault();
          tip("");
          if (!navigator.clipboard) tip("Clipboard tidak tersedia");
          else
            navigator.clipboard
              .writeText(t.getSelection())
              .catch(() => tip("Izin menyalin ditolak"));
        }
        return false;
      }
      return true;
    });
    const fit = new FitAddon();
    t.loadAddon(fit);
    t.open(host.current!);
    const observer = new ResizeObserver(() => {
      if (host.current?.clientWidth) fit.fit();
    });
    observer.observe(host.current!);
    const encoder = new TextEncoder();
    t.onData((s) => {
      const ws = socket.current;
      if (!ready.current || ws?.readyState !== WebSocket.OPEN) return;
      const b = encoder.encode(s);
      for (let i = 0; i < b.length; i += 4096) ws.send(b.subarray(i, i + 4096));
    });
    t.onResize(({ cols, rows }) => {
      const ws = socket.current;
      if (ready.current && ws?.readyState === WebSocket.OPEN)
        ws.send(JSON.stringify({ cols, rows }));
    });
    return () => {
      live.current = false;
      observer.disconnect();
      socket.current?.close();
      t.dispose();
    };
  }, []);
  async function connect(password: string) {
    S("Menghubungkan…");
    try {
      const { ticket } = await api("terminal", { order });
      if (!live.current) return;
      const ws = new WebSocket(
        (location.protocol === "https:" ? "wss://" : "ws://") +
          location.host +
          "/api/console",
      );
      socket.current = ws;
      ws.binaryType = "arraybuffer";
      const t = term.current!;
      t.reset();
      ws.onopen = () => {
        ws.send(JSON.stringify({ ticket, password }));
        password = "";
      };
      ws.onmessage = ({ data }) => {
        if (data === "ready") {
          ready.current = true;
          S("SSH terhubung");
          ws.send(JSON.stringify({ rows: t.rows, cols: t.cols }));
          t.focus();
        } else if (data instanceof ArrayBuffer) t.write(new Uint8Array(data));
      };
      ws.onclose = () => {
        ready.current = false;
        if (live.current)
          S("Koneksi berakhir. Periksa akses dan hubungkan kembali.");
      };
    } catch (e) {
      S((e as Error).message);
    }
  }
  return (
    <>
      <p aria-live="polite">
        {status} {copyTip}
      </p>
      {!connected && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const f = e.currentTarget;
            const password = String(new FormData(f).get("ssh"));
            f.reset();
            connect(password);
          }}
        >
          <input
            type="password"
            name="ssh"
            autoComplete="off"
            placeholder="Password VPS"
            required
            maxLength={512}
          />
          <button className="primary" disabled={connecting}>
            Hubungkan SSH
          </button>
        </form>
      )}
      <div
        className="h-[45dvh] min-w-0 overflow-hidden bg-[#090c15]"
        ref={host}
      />
      {connected && (
        <button onClick={() => socket.current?.close()}>Putuskan SSH</button>
      )}
      <p>
        Salin pilihan dengan Ctrl+Shift+C, tempel dengan Ctrl+V. Sesi maksimal
        15 menit.
      </p>
    </>
  );
}

export default function Console({
  order,
  back,
}: {
  order: string;
  back: () => void;
}) {
  const [tabs, T] = useState([1]),
    [active, A] = useState(1);
  const panel = useRef<HTMLElement>(null);
  const [error, E] = useState("");
  return (
    <section ref={panel} className="bg-inherit overflow-auto">
      <div className="flex flex-wrap gap-2">
        <button onClick={back}>Kembali ke pesanan</button>
        {tabs.map((id) => (
          <button
            key={id}
            className={id === active ? "primary" : "outline"}
            onClick={() => A(id)}
          >
            SSH {id}
          </button>
        ))}
        <button
          disabled={tabs.length >= 4}
          onClick={() => {
            const id = Math.max(...tabs) + 1;
            T([...tabs, id]);
            A(id);
          }}
        >
          Tab baru
        </button>
        {tabs.length > 1 && (
          <button
            onClick={() => {
              const next = tabs.filter((i) => i !== active);
              T(next);
              A(next[0]);
            }}
          >
            Tutup tab
          </button>
        )}
        {document.fullscreenEnabled && (
          <button
            onClick={async () => {
              try {
                if (document.fullscreenElement) await document.exitFullscreen();
                else await panel.current?.requestFullscreen();
              } catch {
                E("Layar penuh tidak tersedia");
              }
            }}
          >
            Layar penuh
          </button>
        )}
      </div>
      {error}
      {tabs.map((id) => (
        <div key={id} hidden={active !== id}>
          <Shell order={order} />
        </div>
      ))}
    </section>
  );
}
