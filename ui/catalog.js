export function catalog($, call, act, guard, current) {
  let choices = ["pump"],
    draft,
    entries,
    version = 0;
  const picker = $("#catalog");
  function sync() {
    $("#choose").hidden = $("#site").value !== "Portfolio";
    $("#choose").textContent =
      "Choose products · " + choices.length + " selected";
  }
  $("#site").onchange = sync;
  sync();
  function refresh() {
    const token = ++version;
    for (const check of picker.querySelectorAll("input[data-product]"))
      check.checked = draft.has(check.value);
    for (const check of picker.querySelectorAll("input[data-family]")) {
      const family = entries.filter((p) => p.Recipe.Family === check.value);
      const n = family.filter((p) => draft.has(p.Recipe.Code)).length;
      check.checked = n === family.length;
      check.indeterminate = n > 0 && n < family.length;
    }
    $("#confirm").disabled = !draft.size;
    if (!draft.size) {
      $("#estimate").textContent = "Select a product or a family.";
      return;
    }
    call("Estimate", [...draft]).then((q) => {
      if (version !== token) return;
      $("#estimate").textContent =
        q.Products.length +
        " products · " +
        q.Tools.length +
        " work cells · $" +
        q.Build / 100 +
        " installation · $" +
        q.Inputs / 100 +
        " inputs · $" +
        q.Payroll / 100 +
        " payroll · $" +
        q.Reserve / 100 +
        " reserve\n" +
        (current()
          ? "Opening estimate only. Expansion invoices determine grant eligibility."
          : "Opening cash $" + q.Cash / 100) +
        "\n" +
        q.Tools.join(" · ") +
        "\n" +
        q.CapacityNote;
    });
  }
  async function open() {
    entries ??= await call("Catalog");
    draft = new Set(current()?.World.Portfolio.Selected || choices);
    const box = $("#products");
    box.replaceChildren();
    function add(key, value, text, group) {
      const label = document.createElement("label");
      const el = document.createElement("input");
      el.type = "checkbox";
      el.value = value;
      el.dataset[key] = "";
      label.append(el, text);
      box.append(label);
      el.onchange = () => {
        for (const c of group) el.checked ? draft.add(c) : draft.delete(c);
        refresh();
      };
    }
    for (const family of new Set(entries.map((p) => p.Recipe.Family))) {
      const members = entries.filter((p) => p.Recipe.Family === family);
      add(
        "family",
        family,
        family,
        members.map((p) => p.Recipe.Code),
      );
      for (const { Recipe: r } of members)
        add("product", r.Code, r.Name + " · $" + r.Price / 100, [r.Code]);
    }
    refresh();
    picker.showModal();
  }
  $("#choose").onclick = $("#revise").onclick = guard(open);
  $("#dismiss").onclick = () => picker.close();
  $("#confirm").onclick = guard(async () => {
    picker.close();
    if (current()) {
      await act("Products", 0, { Tool: [...draft].join(",") });
      return;
    }
    choices = [...draft];
    sync();
  });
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
    mode: () =>
      $("#site").value === "Portfolio"
        ? "Plant:" + choices.join(",")
        : $("#site").value,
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
