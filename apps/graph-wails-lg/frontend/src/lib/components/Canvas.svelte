<script lang="ts">
  // Mounts the GoTTH app's LiteGraph canvas (public/lg/*.js, loaded as
  // classic scripts in order) and hands its window.GGUIX API to the app state.
  import { onMount } from "svelte";
  import { app, type LG } from "$lib/state.svelte";

  const base = import.meta.env.BASE_URL + "lg/";
  function load(src: string): Promise<void> {
    return new Promise((resolve, reject) => {
      const s = document.createElement("script");
      s.src = base + src;
      s.onload = () => resolve();
      s.onerror = () => reject(new Error("failed to load " + src));
      document.head.appendChild(s);
    });
  }

  onMount(async () => {
    const w = window as unknown as { GGUIX?: LG };
    if (!w.GGUIX?.load) {
      // graph.js reads both palettes from this element (graph.Colors).
      const pal = document.createElement("script");
      pal.type = "application/json";
      pal.id = "palettes";
      pal.textContent = JSON.stringify(app.palettes);
      document.head.appendChild(pal);
      await load("litegraph.umd.js");
      await load("geom.js");
      await load("graph.js");
    }
    app.attach(w.GGUIX!);
    w.GGUIX!.setTheme(app.dark);
  });

  $effect(() => {
    const dark = app.dark;
    app.lg?.setTheme(dark);
  });
</script>

<svelte:head><link rel="stylesheet" href="{base}litegraph.css" /></svelte:head>

<div id="canvas-wrap" class="relative h-full w-full overflow-hidden" data-testid="canvas">
  <canvas id="graph" class="block" tabindex="-1"></canvas>
  {#if app.loading}
    <div class="text-muted-foreground pointer-events-none absolute inset-0 grid place-items-center text-sm">Loading…</div>
  {/if}
</div>
