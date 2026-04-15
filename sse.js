"use strict";
if ("EventSource" in window) {
    var evtSource_1 = new EventSource("/live-reload");
    evtSource_1.addEventListener("message", function (e) {
        if (e.data === "reload") {
            console.log("reloading page");
            evtSource_1.close();
            window.location.reload();
        }
    });
    evtSource_1.addEventListener("error", function (e) {
        console.log(e);
    });
}
