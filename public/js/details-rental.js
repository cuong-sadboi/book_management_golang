(() => {
	const API_BASE = 'http://localhost:8080/api';
	const params = new URLSearchParams(window.location.search);
	const rentalId = params.get('id');

	if (!rentalId) {
		alert('Missing rental ID');
		window.location.href = 'index-rental.html';
		return;
	}

	// Wait for elements to be ready
	const waitForElements = () => {
		return new Promise((resolve) => {
			const check = () => {
				const userName = document.getElementById('userName');
				const userId = document.getElementById('userId');
				const userEmail = document.getElementById('userEmail');
				const booksContainer = document.getElementById('booksContainer');
				
				if (userName && userId && userEmail && booksContainer) {
					console.log('✅ All elements ready');
					resolve();
				} else {
					console.log('⏳ Waiting for elements...');
					setTimeout(check, 100);
				}
			};
			check();
		});
	};

	const escapeHtml = (text) => {
		if (text === null || text === undefined) return '';
		const div = document.createElement('div');
		div.textContent = String(text);
		return div.innerHTML;
	};

	const formatDate = (dateStr) => {
		if (!dateStr) return '-';
		const d = new Date(dateStr);
		if (isNaN(d.getTime())) return '-';
		return d.toLocaleString('vi-VN', { 
			year: 'numeric', 
			month: '2-digit', 
			day: '2-digit', 
			hour: '2-digit', 
			minute: '2-digit',
			timeZone: 'Asia/Ho_Chi_Minh'
		});
	};

	const getStatusBadge = (status) => {
		const badges = {
			'active': '<span class="badge bg-success">Active</span>',
			'returned': '<span class="badge bg-secondary">Returned</span>',
			'overdue': '<span class="badge bg-danger">Overdue</span>'
		};
		return badges[status] || `<span class="badge bg-secondary">${escapeHtml(status || '-')}</span>`;
	};

	const loadImageWithFallback = (imgElement, coverPath) => {
		const placeholder = 'https://via.placeholder.com/80x110?text=No+Cover';
		if (!coverPath) { imgElement.src = placeholder; return; }
		const paths = [coverPath, `/uploads/books/${coverPath}`, `../uploads/books/${coverPath}`];
		let index = 0;
		const tryNext = () => {
			if (index >= paths.length) { imgElement.src = placeholder; return; }
			const testImg = new Image();
			testImg.onload = () => { imgElement.src = paths[index]; };
			testImg.onerror = () => { index++; tryNext(); };
			testImg.src = paths[index];
		};
		tryNext();
	};

	// Main initialization - wait for elements first
	waitForElements().then(() => {
		console.log('🚀 Starting fetch for rental:', rentalId);
		
		fetch(`${API_BASE}/rentals?id=${encodeURIComponent(rentalId)}`)
			.then(async (res) => {
				const payload = await res.json().catch(() => null);
				console.log('📦 API Response:', payload);
				
				if (!res.ok) throw new Error(payload?.error || 'Rental not found');
				
				const rental = payload?.data || payload;
				if (!rental || !rental.id) throw new Error('Rental not found');
				
				return rental;
			})
			.then((rental) => {
				console.log('✅ Processing rental:', rental);
				console.log('👤 User:', { id: rental.user_id, name: rental.user_name, email: rental.user_email });
				
				// Update all fields
				const updates = [
					['rentalId', rental.id || '-', false],
					['rentalStatus', getStatusBadge(rental.status), true],
					['rentalDate', formatDate(rental.rental_date), false],
					['dueDate', formatDate(rental.due_date), false],
					['returnDate', formatDate(rental.return_date), false],
					['rentalNotes', rental.notes || '-', false],
					['userId', rental.user_id || '-', false],
					['userName', rental.user_name || 'Unknown User', false],
					['userEmail', rental.user_email || '-', false]
				];

				updates.forEach(([id, content, isHtml]) => {
					const el = document.getElementById(id);
					if (el) {
						if (isHtml) {
							el.innerHTML = content;
						} else {
							el.textContent = content;
						}
						console.log(`✅ Updated #${id}:`, content);
					} else {
						console.error(`❌ Element #${id} NOT FOUND`);
					}
				});

				// Render books
				const booksContainer = document.getElementById('booksContainer');
				if (!booksContainer) {
					console.error('❌ booksContainer not found');
					return;
				}
				
				if (!Array.isArray(rental.items) || rental.items.length === 0) {
					booksContainer.innerHTML = '<div class="col-12"><p class="text-muted">No books in this rental.</p></div>';
					return;
				}
				
				console.log(`📚 Rendering ${rental.items.length} books`);
				
				booksContainer.innerHTML = rental.items.map((item, idx) => {
					const title = escapeHtml(item.book_title || item.title || 'Unknown');
					const isbn = escapeHtml(item.book_isbn || item.isbn || '-');
					const author = escapeHtml(item.book_author || item.author || '-');
					const qty = item.quantity || 1;
					const imgId = `book-img-${idx}`;
					
					return `
						<div class="col-md-6 mb-3">
							<div class="d-flex gap-3 align-items-start p-3 border rounded">
								<img id="${imgId}" 
									 width="80" height="110" 
									 alt="${title}" 
									 style="width:80px;height:110px;object-fit:cover;border-radius:4px;background:#f0f0f0;"
									 data-cover="${escapeHtml(item.cover_image || '')}">
								<div class="flex-grow-1">
									<h6 class="mb-1">${title}</h6>
									<div class="small text-muted">
										<div><strong>ISBN:</strong> ${isbn}</div>
										<div><strong>Author:</strong> ${author}</div>
										<div><strong>Quantity:</strong> ${qty}</div>
										<div><strong>Start:</strong> ${formatDate(item.start_date)}</div>
										<div><strong>End:</strong> ${formatDate(item.end_date)}</div>
										<div><strong>Status:</strong> ${escapeHtml(item.status || '-')}</div>
									</div>
								</div>
							</div>
						</div>
					`;
				}).join('');
				
				// Load images
				rental.items.forEach((item, idx) => {
					const imgEl = document.getElementById(`book-img-${idx}`);
					if (imgEl) {
						loadImageWithFallback(imgEl, item.cover_image);
					}
				});
			})
			.catch((err) => {
				console.error('❌ Error:', err);
				const mainContent = document.getElementById('mainContent');
				if (mainContent) {
					mainContent.innerHTML = `
						<div class="alert alert-danger">
						 Error loading rental: ${escapeHtml(err?.message || String(err))}
						</div>
						<a href="index-rental.html" class="btn btn-outline-secondary">Back</a>
					`;
				}
			});
	});
})();
