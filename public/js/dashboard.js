(() => {
	const API_HOST = `${window.location.protocol}//${window.location.hostname}:8080`;
	const apiUrl = (path) => `${API_HOST}${path}`;

	// Load dashboard stats
	async function loadStats() {
		try {
			const response = await fetch(apiUrl('/api/dashboard/stats'));
			const stats = await response.json();
			
			console.log('Dashboard stats:', stats);

			// Update stat cards
			document.getElementById('totalBooks').textContent = stats.total_books || 0;
			document.getElementById('totalCategories').textContent = stats.total_genres || 0;
			document.getElementById('totalAuthors').textContent = stats.total_authors || 0;
			document.getElementById('totalPublishers').textContent = stats.total_publishers || 0;
			document.getElementById('totalUsers').textContent = stats.total_users || 0;
			document.getElementById('totalRentals').textContent = stats.total_rentals || 0;

			// Book stats
			document.getElementById('rentalBooks').textContent = stats.rental_books || 0;
			document.getElementById('saleBooks').textContent = stats.sale_books || 0;
			document.getElementById('totalStock').textContent = stats.total_stock || 0;

			// Rental status stats
			const totalRentals = stats.total_rentals || 0;
			const activeRentals = stats.active_rentals || 0;
			const overdueRentals = stats.overdue_rentals || 0;
			const returnedRentals = stats.returned_rentals || 0;

			document.getElementById('activeRentals').textContent = activeRentals;
			document.getElementById('overdueRentals').textContent = overdueRentals;
			document.getElementById('returnedRentals').textContent = returnedRentals;

			document.getElementById('totalRentalsForActive').textContent = totalRentals;
			document.getElementById('totalRentalsForOverdue').textContent = totalRentals;
			document.getElementById('totalRentalsForReturned').textContent = totalRentals;

			// Progress bars
			if (totalRentals > 0) {
				document.getElementById('activeProgress').style.width = `${(activeRentals / totalRentals) * 100}%`;
				document.getElementById('overdueProgress').style.width = `${(overdueRentals / totalRentals) * 100}%`;
				document.getElementById('returnedProgress').style.width = `${(returnedRentals / totalRentals) * 100}%`;
			}

			// Overdue alert
			const overdueAlert = document.getElementById('overdueAlert');
			if (overdueRentals > 0) {
				document.getElementById('overdueCount').textContent = overdueRentals;
				overdueAlert.classList.remove('d-none');
			} else {
				overdueAlert.classList.add('d-none');
			}

		} catch (error) {
			console.error('Error loading stats:', error);
		}
	}

	// Load top rented books
	async function loadTopBooks() {
		const tableBody = document.getElementById('topBooksTable');
		
		try {
			const response = await fetch(apiUrl('/api/dashboard/top-books'));
			const books = await response.json();
			
			console.log('Top books:', books);

			if (!books || books.length === 0) {
				tableBody.innerHTML = `
					<tr>
						<td colspan="5" class="text-center text-muted py-4">
							No rental data available
						</td>
					</tr>
				`;
				return;
			}

			tableBody.innerHTML = books.map((book, index) => `
				<tr>
					<td class="text-center">${index + 1}</td>
					<td>${escapeHtml(book.title || 'Unknown')}</td>
					<td>${escapeHtml(book.author || 'Unknown')}</td>
					<td class="text-center">${book.times_rented || 0}</td>
					<td class="text-center">
						<span class="badge ${book.currently_renting > 0 ? 'bg-warning' : 'bg-secondary'}">
							${book.currently_renting || 0}
						</span>
					</td>
				</tr>
			`).join('');

		} catch (error) {
			console.error('Error loading top books:', error);
			tableBody.innerHTML = `
				<tr>
					<td colspan="5" class="text-center text-danger py-4">
						Error loading data
					</td>
				</tr>
			`;
		}
	}

	// Load recent activities
	async function loadActivities() {
		const activitiesList = document.getElementById('activitiesList');
		
		try {
			const response = await fetch(apiUrl('/api/dashboard/activities'));
			const activities = await response.json();
			
			console.log('Activities:', activities);

			if (!activities || activities.length === 0) {
				activitiesList.innerHTML = `
					<div class="text-center text-muted py-4">
						No recent activities
					</div>
				`;
				return;
			}

			activitiesList.innerHTML = activities.map(activity => {
				const timestamp = activity.timestamp ? formatDateTime(activity.timestamp) : '';
				return `
					<div class="activity-item d-flex align-items-start mb-3 pb-3 border-bottom">
						<div class="activity-icon me-3">
							<div class="rounded-circle bg-primary bg-opacity-10 p-2">
								<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" class="text-primary" viewBox="0 0 16 16">
									<path d="M14 4.5V14a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V2a2 2 0 0 1 2-2h5.5L14 4.5zm-3 0A1.5 1.5 0 0 1 9.5 3V1H4a1 1 0 0 0-1 1v12a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1V4.5h-2z"/>
								</svg>
							</div>
						</div>
						<div class="flex-grow-1">
							<div class="fw-medium">${escapeHtml(activity.description || '')}</div>
							<small class="text-muted">${timestamp}</small>
						</div>
					</div>
				`;
			}).join('');

		} catch (error) {
			console.error('Error loading activities:', error);
			activitiesList.innerHTML = `
				<div class="text-center text-danger py-4">
					Error loading activities
				</div>
			`;
		}
	}

	// Helper functions
	function escapeHtml(text) {
		if (text === null || text === undefined) return '';
		const div = document.createElement('div');
		div.textContent = String(text);
		return div.innerHTML;
	}

	function formatDateTime(dateStr) {
		if (!dateStr) return '';
		try {
			const date = new Date(dateStr);
			return date.toLocaleString('vi-VN');
		} catch {
			return dateStr;
		}
	}

	// Activities panel toggle
	function initActivitiesPanel() {
		const toggleBtn = document.getElementById('toggleActivitiesPanel');
		const closeBtn = document.getElementById('closeActivitiesPanel');
		const backdrop = document.getElementById('activitiesBackdrop');
		const panel = document.getElementById('activitiesPanel');
		const refreshBtn = document.getElementById('refreshActivities');

		if (toggleBtn) {
			toggleBtn.addEventListener('click', () => {
				panel.classList.add('show');
				backdrop.classList.add('show');
				loadActivities();
			});
		}

		if (closeBtn) {
			closeBtn.addEventListener('click', () => {
				panel.classList.remove('show');
				backdrop.classList.remove('show');
			});
		}

		if (backdrop) {
			backdrop.addEventListener('click', () => {
				panel.classList.remove('show');
				backdrop.classList.remove('show');
			});
		}

		if (refreshBtn) {
			refreshBtn.addEventListener('click', loadActivities);
		}
	}

	// Stat card click handlers
	function initStatCards() {
		document.querySelectorAll('.stat-card[data-href]').forEach(card => {
			card.style.cursor = 'pointer';
			card.addEventListener('click', () => {
				window.location.href = card.dataset.href;
			});
		});
	}

	// Initialize
	function init() {
		console.log('Initializing dashboard...');
		loadStats();
		loadTopBooks();
		initActivitiesPanel();
		initStatCards();
	}

	// Run on DOM ready
	if (document.readyState === 'loading') {
		document.addEventListener('DOMContentLoaded', init);
	} else {
		init();
	}
})();
