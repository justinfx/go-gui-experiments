<script lang="ts">
  // Lives inside <SvelteFlow> so it can hand the viewport API to the app state.
  import { useSvelteFlow } from "@xyflow/svelte";
  import { app } from "$lib/state.svelte";
  const f = useSvelteFlow();
  app.flow = { setViewport: (v) => f.setViewport(v), getViewport: () => f.getViewport() };
</script>
