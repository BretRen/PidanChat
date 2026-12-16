<script lang="ts">
	import { resolve } from '$app/paths';
</script>

<svelte:head>
	<title>Register · ChatRoom</title>
</svelte:head>

<div class="flex flex-1 items-center justify-center p-8">
	<section class="card w-full max-w-md bg-base-200 shadow-md">
		<div class="card-body">
			<h1 class="card-title">Register</h1>
			<p class="text-base-content/70">
				This page is a static placeholder. Add your registration form here.
			</p>
			<p class="text-sm text-base-content/60">
				When you are ready, connect it to <code class="rounded bg-base-300 px-1">
					POST /api/v1/auth/signup
				</code>.
			</p>
			<a class="btn mt-4 self-start btn-ghost" href={resolve('/')}>Back home</a>
		</div>
	</section>
</div>
