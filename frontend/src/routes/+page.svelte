<svelte:head>
	<title>ChatRoom</title>
</svelte:head>
<!--
	Static landing page. The layout and visual language follow Pdnode Shorturl's home page,
	but all auth, data fetching, and interaction code has been intentionally removed.
	Edit the copy and cards below, then add your own behavior.
-->
<div class="flex h-full w-full flex-col items-center justify-start gap-15 px-4 py-10">
	<section class="flex flex-col items-center justify-center">
		<h1 class="text-center text-5xl font-bold">ChatRoom (Adonisjs Version)</h1>
		<p class="py-6 text-center text-gray-500">
			A workspace chat app built with AdonisJS and SvelteKit, like Slack!
		</p>
	</section>

	<section class="flex flex-col items-center justify-center">
		<h2 class="text-3xl font-bold">Overview</h2>
		<p class="py-6 text-center leading-loose text-gray-500">
			A chatroom, if this thing being successful I'll change the name.
		</p>
	</section>

	<section class="flex flex-col items-center justify-center">
		<h2 class="mb-6 text-3xl font-bold">Features</h2>
		<div class="flex flex-col items-center gap-4 md:flex-row md:flex-wrap md:justify-center">
			<article class="card w-full max-w-96 bg-base-200 shadow-md card-md">
				<div class="card-body">
					<h3 class="card-title">Not Yet</h3>
					<p class="text-gray-600">
						I isn't ready for that
					</p>
				</div>
			</article>
		</div>
	</section>
</div>
