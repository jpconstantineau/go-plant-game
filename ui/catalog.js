// Older managed saves keep their operating controls, without a family selector.
export function catalog($, act, guard) {
  const options = {
    Vehicle: ["Handler slots", 1, 2, 4],
    Staging: ["Staging slots", 1, 4, 12, 24],
    Driver: ["Driver delay (min)", 0, 30, 90],
    Balance: ["Recheck rotors", 0, 1],
    Technicians: ["Technicians", 1, 2],
    Retire: ["Retire WIP", "Finish", "Age", "Economics"],
  };
  for (const [k, [title, ...values]] of Object.entries(options)) {
    const el = document.createElement("select");
    el.id = k;
    values.forEach((v, i) =>
      el.add(new Option(title + " · " + v, k === "Retire" ? i : v)),
    );
    el.onchange = guard(() => act(k, Number(el.value)));
    $("#limits").append(el);
  }
  return {
    paint(w) {
      const p = w.Portfolio;
      $("#portfolio").hidden = !p;
      $("#template").textContent = p ? "Plan selected lines" : "Pump line plan";
      if (!p) return;
      $("#grant").textContent =
        p.Selected.length +
        " products · $" +
        p.Grant / 100 +
        " restricted · $" +
        p.Paid / 100 +
        " applied";
      $("#constraints").textContent =
        p.Wait +
        " · " +
        p.ReworkMinutes +
        " rework min · " +
        p.ExtraTrips +
        " extra travel min";
      for (const id in options) $("#" + id).value = p[id];
    },
  };
}
