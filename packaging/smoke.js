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
  // This test needs the leased benches. The default empty site has no route.
  $("#site").value = "Factory";
  $("form").requestSubmit();
  await until(
    () => !$("#floor").hidden && $("#title").textContent === "Offline test",
  );
  await until(() => $("#shopOrders").textContent.includes("Seal kit"));
  $("#speed0").click();
  await until(() => $("#clock").textContent.includes("Paused"));
  const { Call } = await import("/wails/runtime.js");
  const api = "github.com/jpconstantineau/go-plant-game/plant.Session.";
  const {
    World: { ID, Revision },
  } = await Call.ByName(api + "Snapshot");
  await Call.ByName(api + "Apply", {
    ID,
    Revision,
    Kind: "Advance",
    Value: 5400,
  });
  await until(() => $("#shopOrders").textContent.includes("1/1 received"));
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
