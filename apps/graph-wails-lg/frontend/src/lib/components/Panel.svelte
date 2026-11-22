<script lang="ts">
  // Properties panel (BRIEF 4.3).
  import { app } from "$lib/state.svelte";
  import { floatStep, sliderText } from "$lib/geom";
  import { Input } from "$lib/components/ui/input";
  import { Textarea } from "$lib/components/ui/textarea";
  import { Button } from "$lib/components/ui/button";
  import { Checkbox } from "$lib/components/ui/checkbox";
  import { Label } from "$lib/components/ui/label";
  import { Slider } from "$lib/components/ui/slider";
  import * as Select from "$lib/components/ui/select";

  const d = $derived(app.detail?.detail);
  const f = $derived(app.form);
  // Only a slider the user is touching may edit the form. bits-ui also reports
  // values when the slider mounts or its value prop changes (for example when
  // a new node's details arrive), which falsely marked the panel dirty.
  let sliding = $state<string | null>(null);
</script>

<svelte:window onpointerup={() => (sliding = null)} />

{#snippet err(field: string)}
  {#if app.errors[field]}<p class="text-destructive mt-1 text-xs" data-testid="err-{field}">{app.errors[field]}</p>{/if}
{/snippet}

<div class="flex h-full flex-col overflow-y-auto p-4 text-sm" data-testid="panel">
  {#if !app.header}
    <p class="text-muted-foreground">Select a node.</p>
  {:else}
    <h2 class="mb-3 text-base font-semibold" data-testid="panel-header">{app.header.kind} <span class="text-muted-foreground font-normal">#{app.header.id}</span></h2>
    {#if !d}
      <p class="text-muted-foreground" data-testid="panel-loading">Loading…</p>
      {@render err("_")}
    {:else}
      <div class="grid gap-3" data-testid="panel-form" data-detail-id={d.id}>
        <div>
          <Label for="f-title" class="mb-1">Title</Label>
          <Input id="f-title" bind:value={app.form.title} data-testid="f-title" />
          {@render err("title")}
        </div>
        <div>
          <Label class="mb-1">Status</Label>
          <Select.Root type="single" bind:value={app.form.status}>
            <Select.Trigger class="w-full" data-testid="f-status">{f.status}</Select.Trigger>
            <Select.Content>{#each app.statuses as s (s)}<Select.Item value={s} label={s}>{s}</Select.Item>{/each}</Select.Content>
          </Select.Root>
          {@render err("status")}
        </div>
        {#key d.id}
        {#each d.params as p (p.name)}
          <div>
            <Label for="p-{p.name}" class="mb-1">{p.name}</Label>
            {#if p.type === "float"}
              <div
                class="flex items-center gap-3"
                onpointerdown={() => (sliding = p.name)}
                onkeydown={() => (sliding = p.name)}
                onkeyup={() => (sliding = null)}
                onfocusout={() => (sliding = null)}
                role="group"
              >
                <Slider
                  type="single"
                  min={p.min ?? 0}
                  max={p.max ?? 1}
                  step={floatStep(p.min ?? 0, p.max ?? 1)}
                  value={Number(f.params[p.name]) || 0}
                  onValueChange={(v: number) => {
                    if (sliding !== p.name) return;
                    if (Math.abs(v - (Number(f.params[p.name]) || 0)) > floatStep(p.min ?? 0, p.max ?? 1) / 2) app.form.params[p.name] = sliderText(v);
                  }}
                  class="flex-1"
                />
                <Input id="p-{p.name}" class="w-28" bind:value={app.form.params[p.name]} data-testid="p-{p.name}" />
              </div>
            {:else if p.type === "int"}
              <Input id="p-{p.name}" type="text" inputmode="numeric" bind:value={app.form.params[p.name]} data-testid="p-{p.name}" />
            {:else if p.type === "bool"}
              <div>
                <Checkbox id="p-{p.name}" checked={f.params[p.name] === "true"} onCheckedChange={(v) => (app.form.params[p.name] = v ? "true" : "false")} />
              </div>
            {:else if p.type === "enum"}
              <Select.Root type="single" bind:value={app.form.params[p.name]}>
                <Select.Trigger class="w-full" data-testid="p-{p.name}">{f.params[p.name]}</Select.Trigger>
                <Select.Content>{#each p.options ?? [] as o (o)}<Select.Item value={o} label={o}>{o}</Select.Item>{/each}</Select.Content>
              </Select.Root>
            {:else}
              <Input id="p-{p.name}" bind:value={app.form.params[p.name]} data-testid="p-{p.name}" />
            {/if}
            {@render err("param:" + p.name)}
          </div>
        {/each}
        {/key}
        <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
          <dt class="text-muted-foreground">Upstream</dt><dd data-testid="f-upstream">{d.upstream}</dd>
          <dt class="text-muted-foreground">Downstream</dt><dd data-testid="f-downstream">{d.downstream}</dd>
          <dt class="text-muted-foreground">Cook time</dt><dd>{app.detail!.cookText}</dd>
          <dt class="text-muted-foreground">Updated</dt><dd>{app.detail!.updatedText}</dd>
        </dl>
        <div>
          <Label for="f-notes" class="mb-1">Notes</Label>
          <Textarea id="f-notes" rows={3} class="field-sizing-fixed min-h-0" bind:value={app.form.notes} data-testid="f-notes" />
          {@render err("notes")}
        </div>
        {@render err("_")}
        <div class="flex items-center gap-2">
          <Button disabled={!app.dirty || app.saving} onclick={() => void app.save()} data-testid="save">Save</Button>
          <Button variant="outline" disabled={!app.dirty || app.saving} onclick={() => void app.revert()} data-testid="revert">Revert</Button>
          {#if app.dirty}<span class="text-muted-foreground text-xs" data-testid="dirty">Unsaved changes</span>{/if}
        </div>
      </div>
    {/if}
  {/if}
</div>
