/** Loads the configured Google Tag Manager container. */
(() => {
  "use strict";

  const script = document.currentScript;
  const containerID = script?.dataset.containerId;
  if (!containerID || !/^GTM-[A-Z0-9]+$/.test(containerID)) {
    return;
  }

  window.dataLayer = window.dataLayer || [];
  window.dataLayer.push({
    "gtm.start": Date.now(),
    event: "gtm.js",
  });

  const loader = document.createElement("script");
  const source = new URL("https://www.googletagmanager.com/gtm.js");
  source.searchParams.set("id", containerID);
  loader.async = true;
  loader.src = source.toString();
  script.parentNode?.insertBefore(loader, script);
})();
