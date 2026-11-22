<script lang="ts">
  // One link: a 2 px cubic bezier, Link[type], or Selected when it touches
  // the selected node.
  import type { EdgeProps } from "@xyflow/svelte";
  import { app, type EdgeData } from "$lib/state.svelte";
  import { linkPath } from "$lib/geom";

  let { sourceX, sourceY, targetX, targetY, data }: EdgeProps = $props();
  const e = $derived((data as EdgeData).e);
  const sel = $derived(!!(data as EdgeData).sel);
  const color = $derived(sel ? app.palette!.Selected : app.palette!.Link![e.type]);
</script>

<path d={linkPath(sourceX, sourceY, targetX, targetY)} fill="none" stroke={color} stroke-width="2" />
