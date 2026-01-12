// Load all data-include elements
(function() {
	async function loadIncludes() {
		const elements = document.querySelectorAll('[data-include]');
		
		await Promise.all(
			Array.from(elements).map(async (element) => {
				const url = element.dataset.include;
				try {
					const response = await fetch(url);
					if (response.ok) {
						element.innerHTML = await response.text();
					} else {
						console.error('Failed to load:', url, response.status);
						element.innerHTML = '<div class="alert alert-warning m-2">Failed to load content</div>';
					}
				} catch (error) {
					console.error('Error loading:', url, error);
					element.innerHTML = '<div class="alert alert-danger m-2">Error loading content</div>';
				}
			})
		);
		
		// Initialize layout after all includes are loaded
		if (typeof window.initLayout === 'function') {
			window.initLayout();
		}
	}
	
	// Run when DOM is ready
	if (document.readyState === 'loading') {
		document.addEventListener('DOMContentLoaded', loadIncludes);
	} else {
		loadIncludes();
	}
})();
