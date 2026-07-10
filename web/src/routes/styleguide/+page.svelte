<script lang="ts">
	import { toggleMode } from 'mode-watcher';
	import * as Card from '$lib/components/ui/card';
	import * as Field from '$lib/components/ui/field';
	import * as Alert from '$lib/components/ui/alert';
	import * as Empty from '$lib/components/ui/empty';
	import * as Table from '$lib/components/ui/table';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Badge } from '$lib/components/ui/badge';
	import { Separator } from '$lib/components/ui/separator';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import SunIcon from '@lucide/svelte/icons/sun';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import InfoIcon from '@lucide/svelte/icons/info';
	import InboxIcon from '@lucide/svelte/icons/inbox';
	import DownloadIcon from '@lucide/svelte/icons/download';
	import LayoutGridIcon from '@lucide/svelte/icons/layout-grid';
	import ListIcon from '@lucide/svelte/icons/list';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import FileTextIcon from '@lucide/svelte/icons/file-text';
	import LockIcon from '@lucide/svelte/icons/lock';
	import EllipsisIcon from '@lucide/svelte/icons/ellipsis';

	// Design tokens surfaced as swatches. Each maps to a CSS variable in layout.css.
	const surfaces = [
		{ name: 'background', fg: 'foreground' },
		{ name: 'card', fg: 'card-foreground' },
		{ name: 'primary', fg: 'primary-foreground' },
		{ name: 'secondary', fg: 'secondary-foreground' },
		{ name: 'muted', fg: 'muted-foreground' },
		{ name: 'accent', fg: 'accent-foreground' },
		{ name: 'destructive', fg: 'destructive-foreground' }
	];

	// Chart hues (250 / 290 / 210 / soft / deep) — used for usage-bar segments.
	const chartTokens = ['chart-1', 'chart-2', 'chart-3', 'chart-4', 'chart-5'];

	const buttonVariants = [
		'default',
		'secondary',
		'outline',
		'ghost',
		'destructive',
		'link'
	] as const;

	// Recurring pattern classes from the design language.
	const sectionLabel = 'text-[11px] font-semibold tracking-[.07em] uppercase text-muted-foreground';
	const filterChips = [
		{ label: 'All', active: true },
		{ label: 'Images', active: false },
		{ label: 'Documents', active: false },
		{ label: 'Video', active: false }
	];

	// Usage-bar segments; widths are demo data, colors are the chart tokens.
	const usageSegments = [
		{ label: 'Images', token: 'chart-1', width: '38%' },
		{ label: 'Video', token: 'chart-2', width: '24%' },
		{ label: 'Documents', token: 'chart-3', width: '12%' }
	];
</script>

<svelte:head><title>Design system · Holdfast</title></svelte:head>

<div class="mx-auto flex max-w-4xl flex-col gap-10 p-6 md:p-10">
	<header class="flex items-center justify-between gap-4">
		<div class="flex flex-col gap-1">
			<h1 class="text-2xl font-semibold">Holdfast design system</h1>
			<p class="text-muted-foreground text-sm">
				Clean utilitarian file manager: quiet 1px borders, compact density, one blue accent. Toggle
				the theme to review light & dark.
			</p>
		</div>
		<Button variant="outline" size="icon" onclick={toggleMode} aria-label="Toggle theme">
			<SunIcon class="dark:hidden" />
			<MoonIcon class="hidden dark:block" />
		</Button>
	</header>

	<section class="flex flex-col gap-4">
		<h2 class="text-lg font-semibold">Color</h2>
		<div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
			{#each surfaces as surface (surface.name)}
				<div
					class="flex h-20 flex-col justify-between rounded-lg border p-3"
					style="background: var(--{surface.name}); color: var(--{surface.fg});"
				>
					<span class="font-mono text-xs font-medium">{surface.name}</span>
				</div>
			{/each}
		</div>
		<div class="flex flex-col gap-2">
			<span class={sectionLabel}>Chart</span>
			<div class="flex flex-wrap gap-3">
				{#each chartTokens as token (token)}
					<div class="flex items-center gap-2">
						<span class="size-4 rounded-full border" style="background: var(--{token});"></span>
						<span class="text-muted-foreground font-mono text-xs">{token}</span>
					</div>
				{/each}
			</div>
		</div>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="text-lg font-semibold">Typography</h2>
		<div class="flex flex-col gap-2">
			<p class="text-3xl font-semibold">Instrument Sans — all UI text</p>
			<p class="text-base">
				One sans family across headings and body; weight and size carry the hierarchy.
			</p>
			<p class="text-muted-foreground text-sm">Muted foreground for secondary and helper copy.</p>
			<p class="font-mono text-sm">
				JetBrains Mono — machine values: 2.4 MB · /photos/2026 · 2026-07-10 · v1.4.2
			</p>
			<p class={sectionLabel}>Uppercase section label — 11px semibold, .07em tracking</p>
		</div>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="text-lg font-semibold">Radius & shadows</h2>
		<div class="flex flex-wrap items-end gap-4">
			<div class="flex flex-col items-center gap-1.5">
				<div class="bg-card size-16 rounded-md border"></div>
				<span class="text-muted-foreground font-mono text-[10.5px]">md · controls</span>
			</div>
			<div class="flex flex-col items-center gap-1.5">
				<div class="bg-card size-16 rounded-lg border"></div>
				<span class="text-muted-foreground font-mono text-[10.5px]">lg · cards</span>
			</div>
			<div class="flex flex-col items-center gap-1.5">
				<div class="bg-card size-16 rounded-xl border"></div>
				<span class="text-muted-foreground font-mono text-[10.5px]">xl · panels</span>
			</div>
			<div class="flex flex-col items-center gap-1.5">
				<div class="bg-card flex h-16 items-center rounded-full border px-5">
					<span class="text-muted-foreground text-xs font-medium">pill</span>
				</div>
				<span class="text-muted-foreground font-mono text-[10.5px]">full · chips</span>
			</div>
			<div class="flex flex-col items-center gap-1.5">
				<div class="bg-popover size-16 rounded-lg border shadow-lg"></div>
				<span class="text-muted-foreground font-mono text-[10.5px]">shadow-lg · popover</span>
			</div>
		</div>
		<p class="text-muted-foreground text-sm">
			Surfaces separate by 1px borders, not elevation. Only floating layers (popovers, dropdowns,
			dialogs) get a soft large shadow.
		</p>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="text-lg font-semibold">Buttons</h2>
		<div class="flex flex-wrap items-center gap-3">
			{#each buttonVariants as variant (variant)}
				<Button {variant}>{variant}</Button>
			{/each}
		</div>
		<div class="flex flex-wrap items-center gap-6">
			<div class="flex flex-col gap-2">
				<span class={sectionLabel}>Ghost action button</span>
				<button
					class="border-input bg-card hover:bg-secondary inline-flex h-8 items-center gap-1.5 rounded-lg border px-3 text-sm font-medium transition-colors"
				>
					<DownloadIcon class="size-[15px]" />
					Download
				</button>
			</div>
			<div class="flex flex-col gap-2">
				<span class={sectionLabel}>Segmented control</span>
				<div class="inline-flex overflow-hidden rounded-lg border" role="group">
					<button
						class="bg-secondary text-foreground flex h-[30px] w-9 items-center justify-center"
						aria-pressed="true"
						aria-label="Grid view"
					>
						<LayoutGridIcon class="size-[15px]" />
					</button>
					<button
						class="text-muted-foreground hover:text-foreground flex h-[30px] w-9 items-center justify-center border-l"
						aria-pressed="false"
						aria-label="List view"
					>
						<ListIcon class="size-[15px]" />
					</button>
				</div>
			</div>
			<div class="flex flex-col gap-2">
				<span class={sectionLabel}>Danger — ghost, not filled</span>
				<Button variant="ghost" class="text-destructive hover:text-destructive">Delete</Button>
			</div>
		</div>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="text-lg font-semibold">Badges & filter chips</h2>
		<div class="flex flex-wrap items-center gap-3">
			<Badge>Admin</Badge>
			<Badge variant="secondary">User</Badge>
			<Badge variant="outline">Outline</Badge>
			<Badge variant="destructive">Danger</Badge>
			<span
				class="bg-accent text-accent-foreground inline-flex h-[21px] items-center gap-1 rounded-full px-2.5 text-[11px] font-semibold"
			>
				3 active
			</span>
			<span
				class="bg-accent text-accent-foreground inline-flex h-[21px] items-center gap-1 rounded-full px-2.5 text-[11px] font-semibold"
			>
				<LockIcon class="size-3" />
				password
			</span>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			{#each filterChips as chip (chip.label)}
				<button
					class="inline-flex h-[27px] items-center rounded-full border px-3 text-[12.5px] font-medium transition-colors {chip.active
						? 'bg-accent text-accent-foreground border-transparent'
						: 'text-muted-foreground hover:text-foreground'}"
					aria-pressed={chip.active}
				>
					{chip.label}
				</button>
			{/each}
		</div>
	</section>

	<Separator />

	<div class="grid gap-6 md:grid-cols-2">
		<section class="flex flex-col gap-4">
			<h2 class="text-lg font-semibold">Form</h2>
			<Card.Root>
				<Card.Header>
					<Card.Title>Sign in</Card.Title>
					<Card.Description>Field composition sample.</Card.Description>
				</Card.Header>
				<Card.Content>
					<Field.FieldGroup>
						<Field.Field>
							<Field.FieldLabel for="sg-user">Username</Field.FieldLabel>
							<Input id="sg-user" placeholder="ada" />
						</Field.Field>
						<Field.Field data-invalid>
							<Field.FieldLabel for="sg-pass">Password</Field.FieldLabel>
							<Input id="sg-pass" type="password" aria-invalid value="short" />
							<Field.FieldDescription>Password is too short.</Field.FieldDescription>
						</Field.Field>
					</Field.FieldGroup>
				</Card.Content>
				<Card.Footer>
					<Button class="w-full">Sign in</Button>
				</Card.Footer>
			</Card.Root>
		</section>

		<section class="flex flex-col gap-4">
			<h2 class="text-lg font-semibold">Feedback</h2>
			<Alert.Root>
				<InfoIcon />
				<Alert.Title>Heads up</Alert.Title>
				<Alert.Description>Alerts communicate contextual status.</Alert.Description>
			</Alert.Root>
			<Card.Root>
				<Card.Content class="flex flex-col gap-2 pt-6">
					<Skeleton class="h-4 w-3/4" />
					<Skeleton class="h-4 w-1/2" />
					<Skeleton class="h-4 w-2/3" />
				</Card.Content>
			</Card.Root>
		</section>
	</div>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="text-lg font-semibold">Table</h2>
		<p class="text-muted-foreground text-sm">
			Tables live inside a card: <code class="font-mono text-xs">bg-card border rounded-[11px]</code
			>
			with an uppercase header row; sizes and dates in mono muted.
		</p>
		<div class="bg-card overflow-hidden rounded-[11px] border">
			<Table.Root>
				<Table.Header>
					<Table.Row>
						<Table.Head class={sectionLabel}>Name</Table.Head>
						<Table.Head class={sectionLabel}>Type</Table.Head>
						<Table.Head class="{sectionLabel} text-right">Size</Table.Head>
						<Table.Head class="w-10"></Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					<Table.Row>
						<Table.Cell class="font-medium">report.pdf</Table.Cell>
						<Table.Cell><Badge variant="secondary">PDF</Badge></Table.Cell>
						<Table.Cell class="text-muted-foreground text-right font-mono text-xs"
							>2.4 MB</Table.Cell
						>
						<Table.Cell class="text-muted-foreground text-right">
							<EllipsisIcon class="ml-auto size-4" />
						</Table.Cell>
					</Table.Row>
					<Table.Row class="bg-accent">
						<Table.Cell class="text-accent-foreground font-medium">photos (selected)</Table.Cell>
						<Table.Cell><Badge variant="outline">Folder</Badge></Table.Cell>
						<Table.Cell class="text-muted-foreground text-right font-mono text-xs">—</Table.Cell>
						<Table.Cell class="text-muted-foreground text-right">
							<EllipsisIcon class="ml-auto size-4" />
						</Table.Cell>
					</Table.Row>
				</Table.Body>
			</Table.Root>
		</div>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="text-lg font-semibold">Files</h2>
		<div class="flex flex-wrap items-start gap-4">
			<!-- Folder chip -->
			<button
				class="bg-card hover:bg-secondary flex h-11 min-w-[150px] items-center gap-2.5 rounded-[10px] border px-3.5 text-sm font-medium transition-colors"
			>
				<FolderIcon class="text-muted-foreground size-[18px]" />
				Projects
			</button>

			<!-- File card: image (gradient thumbnail) -->
			<div class="bg-card w-44 overflow-hidden rounded-[11px] border">
				<div
					class="h-[92px]"
					style="background: linear-gradient(140deg, oklch(0.78 0.08 250), oklch(0.6 0.12 250));"
				></div>
				<div class="flex flex-col gap-0.5 px-3 py-2.5">
					<span class="truncate text-sm font-medium">sunrise.jpg</span>
					<span class="text-muted-foreground font-mono text-[10.5px]">3.1 MB</span>
				</div>
			</div>

			<!-- File card: document, selected state -->
			<div
				class="bg-card border-primary ring-primary w-44 overflow-hidden rounded-[11px] border ring-[1.5px]"
			>
				<div class="bg-secondary text-muted-foreground flex h-[92px] items-center justify-center">
					<FileTextIcon class="size-[26px]" />
				</div>
				<div class="flex flex-col gap-0.5 px-3 py-2.5">
					<span class="truncate text-sm font-medium">notes.md (selected)</span>
					<span class="text-muted-foreground font-mono text-[10.5px]">12 KB</span>
				</div>
			</div>
		</div>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="text-lg font-semibold">Storage usage</h2>
		<Card.Root>
			<Card.Content class="flex flex-col gap-3 pt-6">
				<div class="flex items-baseline justify-between">
					<span class={sectionLabel}>Storage</span>
					<span class="text-muted-foreground font-mono text-[10.5px]">412 GB / 2 TB used</span>
				</div>
				<div class="bg-secondary flex h-3.5 overflow-hidden rounded-full">
					{#each usageSegments as segment (segment.token)}
						<div style="width: {segment.width}; background: var(--{segment.token});"></div>
					{/each}
				</div>
				<div class="flex flex-wrap gap-4">
					{#each usageSegments as segment (segment.token)}
						<div class="flex items-center gap-1.5">
							<span class="size-[9px] rounded-full" style="background: var(--{segment.token});"
							></span>
							<span class="text-muted-foreground text-xs">{segment.label}</span>
						</div>
					{/each}
				</div>
			</Card.Content>
		</Card.Root>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="text-lg font-semibold">Empty state</h2>
		<Card.Root>
			<Card.Content class="py-10">
				<Empty.Root>
					<Empty.Header>
						<Empty.Media variant="icon"><InboxIcon /></Empty.Media>
						<Empty.Title>Nothing here yet</Empty.Title>
						<Empty.Description>Empty states guide the next action.</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<Button variant="outline">Create</Button>
					</Empty.Content>
				</Empty.Root>
			</Card.Content>
		</Card.Root>
	</section>
</div>
