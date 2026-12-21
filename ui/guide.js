// Guidance refers only to policies and plans. Operators still run the plant.
export function guide($) {
  const pane = $("#lesson"),
    toggle = $("#help");
  let next,
    shown = true;
  toggle.onclick = () => {
    shown = !shown;
    localStorage.hideLesson = String(!shown);
    pane.hidden = !shown;
  };
  $("#focusLesson").onclick = () => {
    if (next === "#insights") {
      $(next).click();
      return;
    }
    if (
      $("#build").hidden &&
      !$("#switch").hidden &&
      ["#template", "#approve"].includes(next)
    )
      $("#switch").click();
    const el = $(next);
    el.scrollIntoView({ block: "nearest" });
    el.focus();
  };
  let last;
  return (w) => {
    toggle.hidden = w.Mode === "Workshop" || (!w.Site && !w.Line);
    if (last !== w.ID) {
      last = w.ID;
      shown = localStorage.hideLesson !== "true";
      pane.hidden = !shown || toggle.hidden;
    }
    const s = w.Site,
      p = w.Portfolio,
      m = w.Market;
    if (s)
      $("#exposure").textContent =
        "First materials · $" +
        (p ? p.Inputs / 400 : 768).toFixed(2) +
        " before shipping. " +
        (p ? p.CapacityNote : "Keep funds for payroll and utilities.");
    if (toggle.hidden || pane.hidden) return;
    const show = (title, text, where, button) => {
      $("#lessonTitle").textContent = title;
      $("#steps").textContent = text;
      next = where;
      $("#focusLesson").textContent = button;
    };
    if (!s) {
      show(
        "Investigate the pickup",
        "Pause at the deadline. Compare the order with the grinder queue, then locate the cause on the floor.",
        "#insights",
        "Shift report",
      );
      return;
    }

    if (s.Warning && s.Warning !== "Waiting for installer") {
      show("Review the plan", s.Warning, "#template", "Inspect layout");
      return;
    }
    if (s.Quote === 0 && !s.Layout?.length) {
      show(
        "1 · Lay out the line",
        "Drag to orbit, scroll to zoom. Use Plan to place equipment or preview a complete layout. The preview costs nothing.",
        "#template",
        "Find plan",
      );
      return;
    }
    if (s.Target < 8) {
      show(
        "2 · Set staffing",
        "Select a line crew with relief. You need an installer, operators and handlers before the first shipment.",
        "#team",
        "Staffing",
      );
      return;
    }
    if (s.Quote && !s.Approved) {
      show(
        "3 · Approve construction",
        "Check the cost and materials reserve. Approve to let the installer start when you resume.",
        "#approve",
        "Review cost",
      );
      return;
    }
    if (!m?.Orders?.length && !w.Line) {
      show(
        "4 · Run the shift",
        "Pick 60× or run to minute 30 while paused. Follow the installer from the worker list. Use Ⅱ to pause.",
        "#speed60",
        "Speed controls",
      );
      return;
    }
    if (m?.Backlog || p?.Wait || s.Jam) {
      show(
        "Find the constraint",
        p?.Wait || s.Jam || m.Backlog,
        "#insights",
        "See evidence",
      );
      return;
    }
    if (w.Mode === "Portfolio" && m?.Orders?.length) {
      const active = m.Orders.some((o) => o.Received < o.Qty);
      show(
        active ? "Track a promise" : "Choose the next batch",
        active
          ? "Find the order on the floor. Next event pauses at dispatch, receipt or a new commitment."
          : "Larger orders share the same deadline. Check the prepayment and staging space before increasing the limit.",
        active ? "#nextChange" : "#RepeatPolicy",
        active ? "Find next event" : "Review demand",
      );
      return;
    }
    if (m?.Orders?.some((o) => o.Received > 0) || w.Line?.Delivered) {
      show(
        "Delivery recorded",
        "Open Production for the order and dispatch credit. Compare lead time and shop time in Shift report.",
        "#insights",
        "Shift report",
      );
      return;
    }
    show(
      "5 · Watch dispatch",
      "Open Production to inspect the pickup. Run to minute 90, then 150. Cash arrives at departure. Service is scored on customer delivery.",
      "#switch",
      "Find production",
    );
  };
}
