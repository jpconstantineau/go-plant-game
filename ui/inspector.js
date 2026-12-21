const money = (n) => "$" + (n / 100).toFixed(2);
export function inspector($, call, current, scene) {
  let ticket = 0,
    greeting = "",
    back = null;
  const panel = $("#diagnostics");
  function reset() {
    panel.hidden = true;
    back = null;
    ticket++;
    greeting = "";
  }
  try {
    const pref = JSON.parse(localStorage.voice || "null");
    if (pref) {
      $("#endpoint").value = pref.url;
      $("#model").value = pref.model;
    }
  } catch {}
  async function test() {
    const n = ++ticket,
      revision = current().World.Revision,
      id = current().World.ID;
    const url = $("#endpoint").value,
      model = $("#model").value;
    $("#voiceStatus").textContent = "Testing loopback…";
    const result = await call("Voice", url, model).catch(() => "");
    if (
      n !== ticket ||
      current()?.World.ID !== id ||
      current().World.Revision !== revision
    )
      return;
    greeting = result;
    $("#voiceStatus").textContent = result
      ? "Local tone enabled"
      : "Offline wording · endpoint unavailable or invalid response";
    if (result) localStorage.voice = JSON.stringify({ url, model });
    paint(current());
  }
  $("#testVoice").onclick = test;
  $("#mute").onclick = () => {
    ticket++;
    greeting = "";
    localStorage.removeItem("voice");
    $("#voiceStatus").textContent = "Offline";
    paint(current());
  };
  $("#insights").onclick = () => {
    panel.hidden = !panel.hidden;
    if (!panel.hidden) {
      paint(current());
      if (localStorage.voice && !greeting) test();
    }
  };
  $("#locate").onclick = () => {
    const r = current().Report;
    back ??= scene()?.position();
    scene()?.locate(r.X, r.Z);
  };
  $("#back").onclick = () => {
    if (back) scene()?.restore(back);
    reset();
  };
  $("#rule").onclick = () => {
    panel.hidden = true;
    if ($("#build").hidden && !$("#switch").hidden) $("#switch").click();
    const target = current().World.Market
      ? $("#WIP")
      : current().World.Site
        ? $("#team")
        : $("#breaks");
    target.scrollIntoView({ block: "nearest" });
    target.focus();
  };
  function paint(v) {
    if (panel.hidden) return;
    const r = v.Report,
      w = v.World;
    $("#incident").textContent = r.Cause || r.Resource;
    $("#memo").textContent = [
      greeting,
      r.Evidence,
      r.Advice,
      r.Resource + " · current wait " + r.Wait + " s",
      r.Secondary && "Also · " + r.Secondary,
    ]
      .filter(Boolean)
      .join("\n");
    const metrics = $("#metrics");
    const rows = [];
    function row(label, fn) {
      rows.push([label, fn]);
    }
    row("Elapsed", (m) => m.Elapsed + " s");
    row("Mean WIP", (m) => (m.WIPSeconds / m.Elapsed).toFixed(2));
    const mean = (v, n) => (n ? (v / n).toFixed(1) + " min (" + n + ")" : "—");
    row("Order to delivery", (m) => mean(m.LeadMinutes, m.OrderCount));
    row("Release to ready", (m) => mean(m.ShopMinutes, m.ShopCount));
    row("First pass", (m) =>
      m.Inspections ? m.FirstPass + "/" + m.Inspections : "—",
    );
    row("Reworked", (m) => m.Reworked);
    row("Completed", (m) => m.Completed);
    row("Shipped", (m) => m.Shipped);
    row("On time", (m) => (m.Due ? m.Timely + "/" + m.Due : "No due orders"));
    row("Declined", (m) => m.Declined);
    row("Contribution", (m) => money(m.Sales - m.Variable));
    row("Operating cost", (m) => money(m.Expense));
    row("Cash change", (m) => money(m.CashChange));
    row("Utility cost", (m) => money(m.Utilities));
    row("Handler trips", (m) => m.Trips);
    row("Queued", (m) => m.Queue + " s");
    row("Belt jam", (m) => m.Jam + " s");
    if (w.Line)
      w.Line.Cells.forEach((c, i) =>
        row(c.Name + " busy", (m) => m.Machine[i].Busy + " s"),
      );
    const table = document.createElement("table");
    const head = table.insertRow();
    for (const title of ["8 h window", "Current", "Previous"])
      head.insertCell().textContent = title;
    for (const [name, format] of rows) {
      const tr = table.insertRow();
      tr.insertCell().textContent = name;
      for (const period of [w.Observation.Current, w.Observation.Previous])
        tr.insertCell().textContent = period.Elapsed ? format(period) : "—";
    }
    metrics.replaceChildren(table);
    if (w.Market) {
      const note = document.createElement("div");
      const ages = w.Market.Jobs.filter(
        (j) => j.Released && !j.Ready && !j.Cancelled,
      ).map((j) => Math.floor(w.Time / 60) - j.ReleaseAt);
      note.textContent =
        "Open job ages · " + (ages.length ? ages.join(", ") + " min" : "None");
      metrics.append(note);
    }
  }
  return { reset, paint };
}
