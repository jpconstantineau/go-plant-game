const strategies = {
  Busy: ["Release up to 12", "Cap WIP at 2", "Faster saw · $240"],
  Kits: [
    "Bulk cart priority",
    "Reserve crossing for kits",
    "Request extra fleet",
  ],
  Cheap: ["Bulk discount", "Exact packs + freight", "Refuse 25% of units"],
  Holiday: ["Defer service", "Service and pay bills", "Service on account"],
  Second: ["Keep original hall", "Fund + connect · $450", "Build only · $400"],
};
export function rescueUI($, act, guard) {
  const menu = $("#Strategy");
  menu.onchange = guard(() => act("Strategy", Number(menu.value)));
  $("#nextShift").onclick = guard(() => act("NextShift", 0));
  return (v) => {
    const w = v.World,
      a = w.Attempt;
    $("#rescue").hidden = !a;
    $("#tools").hidden = !!a?.Scored && !a.Free;
    $("#export").textContent =
      a?.Scored && !a.Free ? "Continue as sandbox" : "Save copy";
    for (const b of document.querySelectorAll("nav button"))
      b.disabled = !!a?.Scored && !a.Free;
    if (!a) return;
    $("#marketPolicy").hidden = true;
    if (menu.dataset.plant !== w.ID) {
      menu.dataset.plant = w.ID;
      menu.replaceChildren(
        ...strategies[w.Mode]
          .map((s, i) => new Option(s, i))
          .sort((a, b) => a.text.localeCompare(b.text)),
      );
    }
    menu.value = a.Strategy;
    menu.disabled = a.Scored && !a.Free;
    $("#nextShift").disabled = !!v.Speed || menu.disabled;
    $("#period").textContent = a.Free
      ? "Sandbox · original score"
      : "Shifts " + a.Finished + " / " + a.Length;
    $("#period").dataset.count = a.Finished;
    $("#goal").textContent = a.Goal;
    $("#verdict").textContent = a.Result;
    $("#draw").textContent = a.Status;
    const score = (m) =>
      m.Shipped +
      " shipped · " +
      m.Timely +
      "/" +
      m.Due +
      " on time · " +
      m.Queue +
      " queue min · $" +
      (m.Profit / 100).toFixed(2);
    const i = a.Finished - 1;
    const matched = a.BaseHistory?.[i]?.Due > 0;
    const delta = (n) => (n > 0 ? "+" : "") + n;
    const current = a.History[i],
      base = a.BaseHistory?.[i];
    $("#comparison").textContent = matched
      ? "Through shift " +
        (i + 1) +
        " · vs original\n" +
        delta(current.Shipped - base.Shipped) +
        " shipped · " +
        delta(current.Queue - base.Queue) +
        " queue min\n" +
        delta(current.Timely - base.Timely) +
        " on time · " +
        delta((current.Profit - base.Profit) / 100) +
        " USD"
      : "";
    $("#history").textContent = [
      "Seed " + a.Seed,
      "No expansion grants",
      "Original · all " + a.Length + " shifts · " + score(a.Base),
      ...a.History.slice(0, a.Finished).map(
        (h, i) =>
          "Through shift " +
          (i + 1) +
          " · " +
          score(h) +
          (a.BaseHistory?.[i]?.Due
            ? "\nOriginal · " +
              score(a.BaseHistory[i]) +
              "\nClosing policy · " +
              strategies[w.Mode][a.ClosingPolicy[i]]
            : ""),
      ),
    ].join("\n");
  };
}
