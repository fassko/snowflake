const operationalCSV =
  "https://data.gov.lv/dati/dataset/40d80be5-0c09-47c4-80f3-fad4bec19f33/resource/17460efb-ae99-4d1d-8144-1068f184b05f/download/meteo_operativie_dati.csv";

export type LiveSnow = {
  centimetres: number;
  observedAtRiga: string;
  note: string;
};

// readLiveSnow reads the newest RIGASLU snow depth from the public operational file.
// DATETIME in that file is UTC. This is not the sealed Christmas result.
export async function readLiveSnow(): Promise<LiveSnow> {
  const response = await fetch(operationalCSV, {
    headers: { "user-agent": "flareflake/0.1", accept: "text/csv" },
    redirect: "manual",
    next: { revalidate: 300 },
  });
  if (response.status >= 300 && response.status < 400) {
    throw new Error("The open-data file redirected, so the reading was refused");
  }
  if (!response.ok) throw new Error(`The open-data file returned ${response.status}`);
  const text = await response.text();
  const reading = latestSnowa(text.replace(/^\uFEFF/, ""));
  if (!reading) throw new Error("No RIGASLU snow depth in the operational file");
  return {
    centimetres: reading.centimetres,
    observedAtRiga: rigaTime(reading.stamp),
    note: "Public operational file from data.gov.lv. The sealed result is the Christmas morning reading.",
  };
}

function latestSnowa(csv: string): { centimetres: number; stamp: string } | undefined {
  const lines = csv.split(/\r?\n/);
  const header = splitCsv(lines[0] ?? "").map((c) => c.trim());
  const station = header.indexOf("STATION_ID");
  const name = header.indexOf("ABBREVIATION");
  const when = header.indexOf("DATETIME");
  const value = header.indexOf("VALUE");
  if (station < 0 || name < 0 || when < 0 || value < 0) return undefined;
  let best: { centimetres: number; stamp: string } | undefined;
  for (const line of lines.slice(1)) {
    if (!line) continue;
    const cells = splitCsv(line);
    if (cells[station] !== "RIGASLU" || cells[name] !== "SNOWA") continue;
    const stamp = cells[when] ?? "";
    if (best && stamp < best.stamp) continue;
    const centimetres = Number(cells[value]);
    if (!Number.isFinite(centimetres)) continue;
    best = { centimetres, stamp };
  }
  return best;
}

function splitCsv(line: string): string[] {
  const cells: string[] = [];
  let current = "";
  let quoted = false;
  for (let i = 0; i < line.length; i++) {
    const ch = line[i];
    if (ch === '"') {
      if (quoted && line[i + 1] === '"') {
        current += '"';
        i++;
      } else quoted = !quoted;
    } else if (ch === "," && !quoted) {
      cells.push(current);
      current = "";
    } else current += ch;
  }
  cells.push(current);
  return cells;
}

// stamp is "2006.01.02 15:04:05" in UTC.
function rigaTime(stamp: string): string {
  const match = stamp.match(/^(\d{4})\.(\d{2})\.(\d{2}) (\d{2}):(\d{2})/);
  if (!match) return stamp;
  const [, year, month, day, hour, minute] = match;
  const date = new Date(Date.UTC(Number(year), Number(month) - 1, Number(day), Number(hour), Number(minute)));
  return new Intl.DateTimeFormat("en-GB", {
    timeZone: "Europe/Riga",
    day: "numeric",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
  }).format(date);
}
