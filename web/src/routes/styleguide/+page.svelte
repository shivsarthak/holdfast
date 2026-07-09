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

	// Design tokens surfaced as swatches. Each maps to a CSS variable in layout.css.
	const surfaces = [
		{ name: 'background', fg: 'foreground' },
		{ name: 'card', fg: 'card-foreground' },
		{ name: 'primary', fg: 'primary-foreground' },
		{ name: 'secondary', fg: 'secondary-foreground' },
		{ name: 'muted', fg: 'muted-foreground' },
		{ name: 'accent', fg: 'accent-foreground' },
		{ name: 'destructive', fg: 'background' }
	];

	const buttonVariants = [
		'default',
		'secondary',
		'outline',
		'ghost',
		'destructive',
		'link'
	] as const;
</script>

<svelte:head><title>Design system · Cloud</title></svelte:head>

<div class="mx-auto flex max-w-4xl flex-col gap-10 p-6 md:p-10">
	<header class="flex items-center justify-between gap-4">
		<div class="flex flex-col gap-1">
			<h1 class="font-heading text-2xl font-semibold">Cloud design system</h1>
			<p class="text-muted-foreground text-sm">
				Tokens and components for the app. Toggle the theme to review light & dark.
			</p>
		</div>
		<Button variant="outline" size="icon" onclick={toggleMode} aria-label="Toggle theme">
			<SunIcon class="size-4 dark:hidden" />
			<MoonIcon class="hidden size-4 dark:block" />
		</Button>
	</header>

	<section class="flex flex-col gap-4">
		<h2 class="font-heading text-lg font-semibold">Color</h2>
		<div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
			{#each surfaces as surface (surface.name)}
				<div
					class="flex h-20 flex-col justify-between border p-3"
					style="background: var(--{surface.name}); color: var(--{surface.fg});"
				>
					<span class="text-xs font-medium">{surface.name}</span>
				</div>
			{/each}
		</div>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="font-heading text-lg font-semibold">Typography</h2>
		<div class="flex flex-col gap-2">
			<p class="font-heading text-3xl font-semibold">Instrument Sans — headings</p>
			<p class="text-base">Geist — body text, the default sans stack for the interface.</p>
			<p class="text-muted-foreground text-sm">Muted foreground for secondary and helper copy.</p>
			<p class="font-mono text-sm">Monospace for identifiers and code.</p>
		</div>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="font-heading text-lg font-semibold">Buttons</h2>
		<div class="flex flex-wrap items-center gap-3">
			{#each buttonVariants as variant (variant)}
				<Button {variant}>{variant}</Button>
			{/each}
		</div>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="font-heading text-lg font-semibold">Badges</h2>
		<div class="flex flex-wrap items-center gap-3">
			<Badge>Admin</Badge>
			<Badge variant="secondary">User</Badge>
			<Badge variant="outline">Outline</Badge>
			<Badge variant="destructive">Danger</Badge>
		</div>
	</section>

	<Separator />

	<div class="grid gap-6 md:grid-cols-2">
		<section class="flex flex-col gap-4">
			<h2 class="font-heading text-lg font-semibold">Form</h2>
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
			<h2 class="font-heading text-lg font-semibold">Feedback</h2>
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
		<h2 class="font-heading text-lg font-semibold">Table</h2>
		<div class="rounded-lg border">
			<Table.Root>
				<Table.Header>
					<Table.Row>
						<Table.Head>Name</Table.Head>
						<Table.Head>Type</Table.Head>
						<Table.Head class="text-right">Size</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					<Table.Row>
						<Table.Cell class="font-medium">report.pdf</Table.Cell>
						<Table.Cell><Badge variant="secondary">PDF</Badge></Table.Cell>
						<Table.Cell class="text-right">2.4 MB</Table.Cell>
					</Table.Row>
					<Table.Row>
						<Table.Cell class="font-medium">photos</Table.Cell>
						<Table.Cell><Badge variant="outline">Folder</Badge></Table.Cell>
						<Table.Cell class="text-right">—</Table.Cell>
					</Table.Row>
				</Table.Body>
			</Table.Root>
		</div>
	</section>

	<Separator />

	<section class="flex flex-col gap-4">
		<h2 class="font-heading text-lg font-semibold">Empty state</h2>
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
