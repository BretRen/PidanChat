<script lang="ts">
	let year = new Date().getFullYear();
</script>

<footer
	class="footer flex w-full footer-center items-center justify-center bg-base-300 p-4 text-base-content sm:footer-horizontal"
>
	<aside class="flex flex-col items-center justify-center gap-2">
		<p>Copyright © {year} ChatRoom.</p>
		<p class="text-sm opacity-70">
			Landing page based on
			<a
				class="link"
				href="https://git.pdnode.com/Pdnode/shorturl"
				target="_blank"
				rel="noreferrer"
			>
				Pdnode Shorturl
			</a>
			(AGPL-3.0).
		</p>
	</aside>
</footer>
