"use strict";
var evtSource = new EventSource("/live-reload");
evtSource.addEventListener("message", function (e) {
    if (e.data === "reload") {
        console.log("reloading page");
        window.location.reload();
    }
});
evtSource.addEventListener("error", function (e) {
    console.log(e);
});
