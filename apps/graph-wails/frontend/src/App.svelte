<script lang="ts">
  import { onMount } from "svelte";
  import { ModeWatcher } from "mode-watcher";
  import { SvelteFlowProvider } from "@xyflow/svelte";
  import { app, type Size, type Theme } from "$lib/state.svelte";
  import { statusLine } from "$lib/geom";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Select from "$lib/components/ui/select";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { ResizablePaneGroup, ResizablePane, ResizableHandle } from "$lib/components/ui/resizable";
  import Canvas from "$lib/components/Canvas.svelte";
  import Panel from "$lib/components/Panel.svelte";
  import { runBench } from "./bench/bench";

  let findText = $state("");
  const themes: Record<Theme, string> = { system: "System", light: "Light", dark: "Dark" };

  onMount(async () => {
    await app.init();
    // Wait for the canvas to mount and hand over the viewport API.
    while (!app.flow || !app.pane) await new Promise((r) => requestAnimationFrame(r));
    if (app.bench) void runBench();
    else {
      await app.loadGraph();
      if (app.info?.selectId) await app.select(app.info.selectId);
    }
  });

  function keydown(e: KeyboardEvent) {
    const t = e.target as HTMLElement | null;
    const typing = !!t && (t.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(t.tagName) || t.closest("[role=listbox],[role=dialog],[role=alertdialog]") != null);
    if (app.confirm) return;
    if (e.key === "Escape" && !typing) {
      void app.select(null);
    } else if ((e.key === "f" || e.key === "F") && !typing && !e.metaKey && !e.ctrlKey && !e.altKey) {
      e.preventDefault();
      void app.fit();
    }
  }
</script>

<svelte:window onkeydown={keydown} />
<ModeWatcher defaultMode="system" />

{#if app.ready}
  <div class="bg-background text-foreground flex h-screen flex-col">
    <div class="flex items-center gap-2 border-b px-2 py-1.5" data-testid="toolbar">
      <Select.Root type="single" value={app.size} onValueChange={(v) => void app.setSize(v as Size)}>
        <Select.Trigger class="w-28" data-testid="size">{app.size === "small" ? "Small" : "Large"}</Select.Trigger>
        <Select.Content>
          <Select.Item value="small" label="Small">Small</Select.Item>
          <Select.Item value="large" label="Large">Large</Select.Item>
        </Select.Content>
      </Select.Root>
      <Button variant="outline" onclick={() => void app.fit()} data-testid="fit">Fit</Button>
      <span class="w-12 text-right text-sm tabular-nums" data-testid="zoom">{Math.round(app.zoom * 100)}%</span>
      <Input
        class="w-56"
        placeholder="Find node"
        bind:value={findText}
        data-testid="find"
        onkeydown={(e) => {
          if (e.key === "Enter") void app.find(findText);
        }}
      />
      <div class="flex-1"></div>
      <Select.Root type="single" value={app.theme} onValueChange={(v) => app.setTheme(v as Theme)}>
        <Select.Trigger class="w-28" data-testid="theme">{themes[app.theme]}</Select.Trigger>
        <Select.Content>
          {#each Object.entries(themes) as [k, label] (k)}<Select.Item value={k} {label}>{label}</Select.Item>{/each}
        </Select.Content>
      </Select.Root>
    </div>
    <ResizablePaneGroup direction="horizontal" class="min-h-0 flex-1">
      <ResizablePane defaultSize={70} minSize={30} class="min-w-0">
        <SvelteFlowProvider><Canvas /></SvelteFlowProvider>
      </ResizablePane>
      <ResizableHandle class="w-1" />
      <ResizablePane defaultSize={30} minSize={15} class="min-w-0"><Panel /></ResizablePane>
    </ResizablePaneGroup>
    <div class="text-muted-foreground border-t px-3 py-1 text-xs" data-testid="status">
      {statusLine(app.nodeCount, app.linkCount, app.zoom, app.selectedTitle, app.lastFetchMs)}
    </div>
  </div>

  <AlertDialog.Root open={!!app.confirm} onOpenChange={(o) => !o && app.answerConfirm(false)}>
    <AlertDialog.Content data-testid="confirm-dialog">
      <AlertDialog.Header><AlertDialog.Title>Discard unsaved changes?</AlertDialog.Title></AlertDialog.Header>
      <AlertDialog.Footer>
        <AlertDialog.Cancel onclick={() => app.answerConfirm(false)}>Cancel</AlertDialog.Cancel>
        <AlertDialog.Action onclick={() => app.answerConfirm(true)}>Discard</AlertDialog.Action>
      </AlertDialog.Footer>
    </AlertDialog.Content>
  </AlertDialog.Root>
{/if}
