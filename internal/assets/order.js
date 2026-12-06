(function () {
  var el = document.getElementById("order-live");
  if (!el || !window.WebSocket) return;
  var orderId = el.getAttribute("data-order-id");
  if (!orderId) return;

  var proto = location.protocol === "https:" ? "wss:" : "ws:";
  var ws = null;
  var retry = null;

  function connect() {
    ws = new WebSocket(proto + "//" + location.host + "/ws");
    ws.addEventListener("open", function () {
      ws.send(JSON.stringify({ type: "subscribe", topic: "order:" + orderId }));
    });
    ws.addEventListener("message", function (ev) {
      try {
        var m = JSON.parse(ev.data);
        if (m.type && m.type.indexOf("order_") === 0) {
          window.location.reload();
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
    if (ws) ws.close();
  });
})();
