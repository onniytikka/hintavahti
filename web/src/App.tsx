import { useEffect, useState } from "react";

// Shapes of the Go API's JSON answers.
type Price = { starts_at: string; eur_mwh: number; c_kwh: number };
type DayResponse = { area: string; date: string; prices: Price[] };
type CheapestResponse = {
  hours: number;
  starts_at: string;
  ends_at: string;
  average_c: number;
  prices: Price[];
};

const timeFmt = new Intl.DateTimeFormat("fi-FI", { hour: "2-digit", minute: "2-digit", timeZone: "Europe/Helsinki" });
const fmt = (iso: string) => timeFmt.format(new Date(iso));

// YYYY-MM-DD of today + offset days in Finnish time.
function finnishDate(offsetDays: number): string {
  const d = new Date(Date.now() + offsetDays * 86_400_000);
  return new Intl.DateTimeFormat("sv-SE", { timeZone: "Europe/Helsinki" }).format(d);
}

async function getJSON<T>(url: string): Promise<T> {
  const res = await fetch(url);
  const body = await res.json();
  if (!res.ok) throw new Error(body.error ?? `HTTP ${res.status}`);
  return body as T;
}

export default function App() {
  const [date, setDate] = useState(finnishDate(0));
  const [hours, setHours] = useState(3);
  const [day, setDay] = useState<DayResponse | null>(null);
  const [cheapest, setCheapest] = useState<CheapestResponse | null>(null);
  const [error, setError] = useState("");

  // Reload whenever the date or the window length changes. `ignore` stops an old,
  // slower request from overwriting the answer to a newer one.
  useEffect(() => {
    let ignore = false;
    setError("");
    Promise.all([
      getJSON<DayResponse>(`/api/prices?date=${date}`),
      getJSON<CheapestResponse>(`/api/cheapest?date=${date}&hours=${hours}`).catch(() => null),
    ])
      .then(([d, c]) => {
        if (!ignore) {
          setDay(d);
          setCheapest(c);
        }
      })
      .catch((e: Error) => !ignore && setError(e.message));
    return () => {
      ignore = true;
    };
  }, [date, hours]);

  const prices = day?.prices ?? [];
  const max = Math.max(1, ...prices.map((p) => p.c_kwh));
  const inWindow = new Set(cheapest?.prices.map((p) => p.starts_at));

  return (
    <main>
      <h1>Hintavahti</h1>
      <p className="lead">Finnish spot electricity prices and the cheapest time to use power.</p>

      <div className="controls">
        <label>
          Day
          <select value={date} onChange={(e) => setDate(e.target.value)}>
            <option value={finnishDate(-1)}>Yesterday</option>
            <option value={finnishDate(0)}>Today</option>
            <option value={finnishDate(1)}>Tomorrow</option>
          </select>
        </label>
        <label>
          I need
          <select value={hours} onChange={(e) => setHours(Number(e.target.value))}>
            {[1, 2, 3, 4, 6, 8].map((h) => (
              <option key={h} value={h}>
                {h} h
              </option>
            ))}
          </select>
        </label>
      </div>

      {error && <p className="error">{error}</p>}

      {cheapest ? (
        <p className="answer">
          Cheapest {cheapest.hours} h: <strong>{fmt(cheapest.starts_at)}–{fmt(cheapest.ends_at)}</strong>, on average{" "}
          <strong>{cheapest.average_c.toFixed(2)} c/kWh</strong> (without tax and margin).
        </p>
      ) : (
        !error && <p className="answer">No prices for this day yet. Tomorrow's are published around 14:00.</p>
      )}

      <div className="chart" role="img" aria-label="Price for each 15 minutes of the day">
        {prices.map((p) => (
          <div
            key={p.starts_at}
            className={inWindow.has(p.starts_at) ? "bar cheap" : "bar"}
            style={{ height: `${Math.max(2, (Math.max(0, p.c_kwh) / max) * 100)}%` }}
            title={`${fmt(p.starts_at)}  ${p.c_kwh.toFixed(2)} c/kWh`}
          />
        ))}
      </div>
      <div className="axis">
        <span>00</span>
        <span>06</span>
        <span>12</span>
        <span>18</span>
        <span>24</span>
      </div>
    </main>
  );
}
