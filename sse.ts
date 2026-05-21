if ("EventSource" in window) {
  const evtSource = new EventSource("/live-reload");
  evtSource.addEventListener("message", (e) => {
    if (e.data === "reload") {
      console.log("reloading page");
      evtSource.close();
      window.location.reload();
    }
  });
  evtSource.addEventListener("error", (e) => {
    console.error(e);
  });
}
