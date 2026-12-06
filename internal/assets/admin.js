(function () {
  var el = document.getElementById("admin-live");
  if (!el || !window.WebSocket) return;

  var proto = location.protocol === "https:" ? "wss:" : "ws:";
  var ws = null;
  var retry = null;
  var reloadTimer = null;

  function scheduleReload() {
    clearTimeout(reloadTimer);
    reloadTimer = setTimeout(function () {
      window.location.reload();
    }, 1200);
  }

  function connect() {
    ws = new WebSocket(proto + "//" + location.host + "/ws");
    ws.addEventListener("open", function () {
      ws.send(JSON.stringify({ type: "subscribe", topic: "admin" }));
      ws.send(JSON.stringify({ type: "subscribe", topic: "admin:notifications" }));
    });
    ws.addEventListener("message", function (ev) {
      try {
        var m = JSON.parse(ev.data);
        if (
          m.type === "notification" ||
          (m.type && m.type.indexOf("order_") === 0)
        ) {
          scheduleReload();
        }
      } catch (e) {}
    });
    ws.addEventListener("close", function () {
      clearTimeout(retry);
      retry = setTimeout(connect, 3000);
    });
    ws.addEventListener("error", function () {
      if (ws) ws.close();
    });
  }

  connect();
  window.addEventListener("beforeunload", function () {
    clearTimeout(retry);
    clearTimeout(reloadTimer);
    if (ws) ws.close();
  });
})();
