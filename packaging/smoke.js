(async () => {
  const $ = (s) => document.querySelector(s);
  const pause = () => new Promise((r) => setTimeout(r, 80));
  async function until(condition) {
    while (!condition()) await pause();
  }
  await until(
    () =>
      $("#library") &&
      !$("#library").hidden &&
      $("canvas") &&
      $("#list").innerText.includes("No saves"),
  );
  $("#name").value = "Offline test";
  $("#site").value = "Portfolio";
  $("#site").dispatchEvent(new Event("change"));
  $("form").requestSubmit();
  await until(
    () => !$("#floor").hidden && $("#title").textContent === "Offline test",
  );
  $("#template").click();
  await until(
    () =>
      $("#price").textContent.endsWith("to build") &&
      !$("#price").textContent.startsWith("$0.00"),
  );
  $("#team").value = "9";
  $("#team").dispatchEvent(new Event("change"));
  await pause();
  await pause();
  $("#approve").click();
  await until(() => $("#progress").textContent.includes("Approved"));
  for (const n of [60, 150]) {
    $("#to" + n).click();
    await until(() => $("#to" + n).disabled);
  }
  $("#switch").click();
  await until(() => $("#line h2")?.textContent.includes("1 / 1 on time"));
  $("#export").click();
  await until(() => $("output").innerText.includes(".sqlite"));
  $("#leave").click();
  const copy = () =>
    Array.from(document.querySelectorAll("#list button")).find((b) =>
      b.textContent.includes("Copy"),
    );
  await until(copy);
  copy().click();
  await until(
    () =>
      $("#title").innerText.includes("Copy") &&
      $("#clock").innerText.includes("Paused"),
  );
  $("#leave").click();
  await until(() => !$("#library").hidden && copy());
  const { Events } = await import("/wails/runtime.js");
  Events.Emit("self-test-success");
})();
