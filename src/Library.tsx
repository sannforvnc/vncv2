type Game = {
  id: string;
  game: string;
  state: string;
  version: string;
  title: string;
  description: string;
  instructions: string;
  category: string;
  cover: string;
  passed: boolean;
  filename: string;
  sha256: string;
  bytes: number;
  result: string;
  created: string;
  uploader: string;
  compatibility: string;
  endpoints: string[];
  kib: number;
  active: number;
  listeners: number;
  events?: { result: string; created: string; bytes: number }[];
  reviews?: { action: string; note: string; actor: string }[];
};
export default function Library({
  data,
  busy,
  save,
}: {
  data: Game[];
  busy: boolean;
  save: (payload: unknown) => void;
}) {
  function fields(g?: Game) {
    return (
      <>
        <label>
          Nama
          <input
            name="title"
            defaultValue={g?.title}
            required
            maxLength={100}
          />
        </label>
        <label>
          Kategori
          <input name="category" defaultValue={g?.category} required />
        </label>
        <label>
          Deskripsi
          <textarea name="description" defaultValue={g?.description} required />
        </label>
        <label>
          Petunjuk kontrol
          <textarea
            name="instructions"
            defaultValue={g?.instructions}
            required
          />
        </label>
        <label>
          URL sampul HTTPS
          <input
            type="url"
            name="cover"
            pattern="https://.+"
            defaultValue={g?.cover}
          />
        </label>
      </>
    );
  }
  return (
    <>
      <h2>J2ME Management · Game Library</h2>
      <p>FreeJ2ME · MIDP · 240 × 320 · 384 MiB · ½ CPU</p>
      <details className="panel">
        <summary>Unggah game atau versi baru</summary>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            save(new FormData(e.currentTarget));
          }}
        >
          <label>
            Game
            <select name="game">
              <option value="">Game baru</option>
              {Array.from(new Map(data.map((g) => [g.game, g])).values()).map(
                (g) => (
                  <option key={g.game} value={g.game}>
                    {g.title}
                  </option>
                ),
              )}
            </select>
          </label>
          <p>Untuk versi baru, metadata judul mengikuti game yang dipilih.</p>
          {fields()}
          <label>
            Versi sesuai manifest
            <input name="version" required />
          </label>
          <label>
            JAR atau ZIP (maks. 4 MiB)
            <input name="jar" required type="file" accept=".jar,.zip" />
          </label>
          <label>
            JAD pendamping JAR
            <input name="jad" type="file" accept=".jad" />
          </label>
          <label>
            Kompatibilitas
            <input name="compatibility" required />
          </label>
          <fieldset>
            <legend>Akses · kosong untuk semua pelanggan aktif</legend>
            <label>
              ID paket
              <input type="number" min={1} name="product" />
            </label>
            <label>
              UUID pelanggan
              <input name="customer" />
            </label>
            <label>
              Level reseller
              <input name="level" />
            </label>
          </fieldset>
          <label>
            Tujuan jaringan (host:port per baris, kosong untuk offline)
            <textarea name="endpoints" />
          </label>
          <label>
            KiB/detik
            <input
              type="number"
              min={8}
              max={512}
              name="kib"
              defaultValue={64}
              required
            />
          </label>
          <button className="primary" disabled={busy}>
            Unggah dan periksa
          </button>
        </form>
      </details>
      {data.map((g) => (
        <article key={g.id} className="panel grid gap-2 break-words">
          <strong>
            {g.title} · {g.version} · {g.state}
          </strong>
          <p>
            {g.result} · {g.filename} · {g.bytes} B
          </p>
          <small className="break-all">SHA-256 {g.sha256}</small>
          <small>
            {g.uploader} · {new Date(g.created).toLocaleString("id-ID")}
          </small>
          <details>
            <summary>Diagnostik jaringan</summary>
            <p>
              {g.endpoints.join(", ") || "Offline"} · {g.kib} KiB/s · 1 koneksi
            </p>
            <p>
              Proses API ini: {g.listeners} sesi jaringan · {g.active} koneksi
              aktif saat dimuat
            </p>
            {g.events?.map((e, i) => (
              <p key={i}>
                {new Date(e.created).toLocaleString("id-ID")} · {e.result} ·{" "}
                {e.bytes} B
              </p>
            )) ?? "Belum ada data"}
          </details>
          <details>
            <summary>Edit metadata</summary>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                save({
                  id: g.id,
                  action: "edit",
                  ...Object.fromEntries(new FormData(e.currentTarget)),
                });
              }}
            >
              {fields(g)}
              <button disabled={busy}>Simpan metadata</button>
            </form>
          </details>
          {g.reviews?.map((r, i) => (
            <p key={i}>
              {r.action} · {r.actor} · {r.note}
            </p>
          ))}
          {g.passed && g.state === "SCANNING" && (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                save({
                  id: g.id,
                  action: "approve",
                  note: new FormData(e.currentTarget).get("note"),
                });
              }}
            >
              <label>
                Catatan tinjauan
                <input name="note" required maxLength={500} />
              </label>
              <button disabled={busy}>Setujui</button>
            </form>
          )}
          <div className="flex flex-wrap gap-2">
            {g.state === "APPROVED" && (
              <button
                className="primary"
                disabled={busy}
                onClick={() => save({ id: g.id, action: "publish" })}
              >
                Publikasikan
              </button>
            )}
            {g.state === "PUBLISHED" ? (
              <button
                className="outline"
                disabled={busy}
                onClick={() => save({ id: g.id, action: "disable" })}
              >
                Nonaktifkan segera
              </button>
            ) : (
              <>
                {g.state !== "REJECTED" && (
                  <button
                    disabled={busy}
                    onClick={() => save({ id: g.id, action: "reject" })}
                  >
                    Tolak
                  </button>
                )}
                <button
                  disabled={busy}
                  onClick={() => {
                    if (confirm("Arsipkan seluruh versi game?"))
                      save({ id: g.id, action: "archive" });
                  }}
                >
                  Arsipkan game
                </button>
              </>
            )}
          </div>
        </article>
      ))}
    </>
  );
}
