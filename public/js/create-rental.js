// Create Rental page logic
(() => {
	const API_BASE = 'http://localhost:8080/api';
	const form = document.getElementById('rentalForm');
	const btnAddBook = document.getElementById('btnAddBook');
	const selectedBooksContainer = document.getElementById('selectedBooksContainer');
	const booksEmptyState = document.getElementById('booksEmptyState');
	const bookSearchModalEl = document.getElementById('bookSearchModal');
	const bookSearchInput = document.getElementById('bookSearchInput');
	const bookSearchResults = document.getElementById('bookSearchResults');
	
	if (!form || !bookSearchModalEl) return;
	
	const bookSearchModal = new bootstrap.Modal(bookSearchModalEl);
	
	// User search elements
	const userSearchInput = document.getElementById('userSearchInput');
	const userSearchResults = document.getElementById('userSearchResults');
	const userIdInput = document.getElementById('userId');
	const selectedUserContainer = document.getElementById('selectedUserContainer');
	const selectedUserName = document.getElementById('selectedUserName');
	const selectedUserEmail = document.getElementById('selectedUserEmail');
	const clearUserBtn = document.getElementById('clearUserBtn');
	
	// New user form elements
	const newUserContainer = document.getElementById('newUserContainer');
	const newUserName = document.getElementById('newUserName');
	const newUserUsername = document.getElementById('newUserUsername');
	const newUserEmail = document.getElementById('newUserEmail');
	const newUserAge = document.getElementById('newUserAge');
	const newUserLocation = document.getElementById('newUserLocation');
	const newUserNote = document.getElementById('newUserNote');
	const cancelNewUserBtn = document.getElementById('cancelNewUserBtn');

	const MAX_BOOKS = 5;
	let allBooks = [];
	let allUsers = [];
	let selectedBooks = [];
	let searchDebounce;
	let isCreatingNewUser = false;

	// Helper: Escape HTML
	const escapeHtml = (text) => {
		if (!text) return '';
		const div = document.createElement('div');
		div.textContent = text;
		return div.innerHTML;
	};

	// Helper: Get cover image URL
	const getCoverImageUrl = (cover) => {
		if (!cover) return 'https://via.placeholder.com/50x70?text=No+Cover';
		const s = String(cover).trim();
		if (/^https?:\/\//i.test(s)) return s;
		if (s.startsWith('//')) return window.location.protocol + s;
		const raw = s.replace(/^\/+/, '');
		return `${window.location.origin}/uploads/books/${raw}`;
	};

	// Helper: Get cover image candidates (for fallback)
	const getCoverCandidates = (cover) => {
		const placeholder = 'https://via.placeholder.com/80x110?text=No+Cover';
		if (!cover) return [placeholder];
		const s = String(cover).trim();
		const c = [];
		if (/^https?:\/\//i.test(s)) {
			c.push(s);
		} else if (s.startsWith('//')) {
			c.push(window.location.protocol + s);
		} else {
			const raw = s.replace(/^\/+/, '');
			c.push(`${window.location.origin}/uploads/books/${raw}`);
			c.push(`${window.location.origin}/uploads/${raw}`);
			c.push(`${window.location.origin}/${raw}`);
		}
		c.push(placeholder);
		return Array.from(new Set(c.filter(Boolean)));
	};

	// Helper: Image fallback
	window.imgFallback = function(img) {
		try {
			const list = (img.dataset.srcs || '').split('||').filter(Boolean);
			let idx = parseInt(img.dataset.srcIdx || '0', 10);
			idx++;
			if (idx < list.length) {
				img.dataset.srcIdx = idx;
				img.src = list[idx];
			} else {
				img.onerror = null;
			}
		} catch (e) {
			img.onerror = null;
		}
	};

	// Helper: Initialize images
	const initImages = (root = document) => {
		(root.querySelectorAll ? root.querySelectorAll('img[data-srcs]') : []).forEach(img => {
			const list = (img.dataset.srcs || '').split('||').filter(Boolean);
			if (!list.length) return;
			img.dataset.srcIdx = img.dataset.srcIdx || '0';
			img.onerror = function(){ window.imgFallback(this); };
		});
	};

	// Helper: Get Vietnam datetime-local format
	const getVietnamDateTimeLocal = (daysFromNow = 0) => {
		const d = new Date();
		d.setDate(d.getDate() + daysFromNow);
		const vnOptions = { 
			timeZone: 'Asia/Ho_Chi_Minh', 
			year: 'numeric', 
			month: '2-digit', 
			day: '2-digit', 
			hour: '2-digit', 
			minute: '2-digit',
			hour12: false 
		};
		const parts = new Intl.DateTimeFormat('en-CA', vnOptions).formatToParts(d);
		let year = '', month = '', day = '', hour = '', minute = '';
		parts.forEach(p => {
			if (p.type === 'year') year = p.value;
			if (p.type === 'month') month = p.value;
			if (p.type === 'day') day = p.value;
			if (p.type === 'hour') hour = p.value;
			if (p.type === 'minute') minute = p.value;
		});
		return `${year}-${month}-${day}T${hour}:${minute}`;
	};

	// Set default due date (14 days from now)
	const dueDateInput = document.getElementById('dueDate');
	if (dueDateInput) {
		dueDateInput.value = getVietnamDateTimeLocal(14);
	}

	// Get current datetime for start date
	const getCurrentDateTime = () => {
		const local = getVietnamDateTimeLocal(0);
		return local.replace('T', ' ') + ':00';
	};

	// ==================== USER SEARCH ====================
	const loadUsers = async () => {
		try {
			const res = await fetch(`${API_BASE}/users?per_page=10000`);
			const data = await res.json();
			allUsers = (data.data || data || []).filter(u => !u.deleted_at);
			console.log('Users loaded:', allUsers.length);
		} catch (e) {
			console.error('Error loading users:', e);
			allUsers = [];
		}
	};

	const searchUsers = (query) => {
		const q = query.toLowerCase().trim();
		if (!q) return allUsers.slice(0, 10);
		return allUsers.filter(u => 
			(u.name && u.name.toLowerCase().includes(q)) ||
			(u.email && u.email.toLowerCase().includes(q)) ||
			(u.username && u.username.toLowerCase().includes(q))
		).slice(0, 10);
	};

	const renderUserSearchResults = (users, query) => {
		let html = '';
		if (users.length > 0) {
			html = users.map(u => `
				<div class="user-search-item" data-user-id="${u.id}" data-name="${escapeHtml(u.name)}" data-email="${escapeHtml(u.email)}">
					<strong>${escapeHtml(u.name)}</strong><br>
					<small class="text-muted">${escapeHtml(u.email)}</small>
				</div>
			`).join('');
		}
		if (query.trim()) {
			html += `
				<div class="user-search-item create-new" data-action="create-new">
					<i class="bi bi-person-plus me-2"></i>
					Create new user "${escapeHtml(query)}"
				</div>
			`;
		} else if (users.length === 0) {
			html = `<div class="user-search-item text-muted" style="cursor: default;">No users found.</div>`;
		}
		userSearchResults.innerHTML = html;
		userSearchResults.classList.add('show');
		
		userSearchResults.querySelectorAll('.user-search-item[data-user-id]').forEach(item => {
			item.addEventListener('click', () => selectUser(item.dataset.userId, item.dataset.name, item.dataset.email));
		});
		userSearchResults.querySelector('.user-search-item[data-action="create-new"]')?.addEventListener('click', () => {
			showNewUserForm(query);
		});
	};

	const selectUser = (userId, name, email) => {
		userIdInput.value = userId;
		selectedUserName.textContent = name;
		selectedUserEmail.textContent = email;
		userSearchInput.style.display = 'none';
		userSearchResults.classList.remove('show');
		selectedUserContainer.style.display = 'block';
		newUserContainer.style.display = 'none';
		isCreatingNewUser = false;
	};

	const showNewUserForm = (searchQuery) => {
		userSearchInput.style.display = 'none';
		userSearchResults.classList.remove('show');
		selectedUserContainer.style.display = 'none';
		newUserContainer.style.display = 'block';
		isCreatingNewUser = true;
		if (searchQuery.includes('@')) {
			newUserEmail.value = searchQuery;
			newUserName.value = '';
		} else {
			newUserName.value = searchQuery;
			newUserEmail.value = '';
		}
		userIdInput.value = '';
		newUserName.focus();
	};

	const clearUserSelection = () => {
		userIdInput.value = '';
		userSearchInput.value = '';
		userSearchInput.style.display = 'block';
		selectedUserContainer.style.display = 'none';
		newUserContainer.style.display = 'none';
		isCreatingNewUser = false;
		newUserName.value = '';
		newUserUsername.value = '';
		newUserEmail.value = '';
		newUserAge.value = '';
		newUserLocation.value = '';
		newUserNote.value = '';
		userSearchInput.focus();
	};

	userSearchInput?.addEventListener('input', (e) => {
		clearTimeout(searchDebounce);
		searchDebounce = setTimeout(() => {
			const results = searchUsers(e.target.value);
			renderUserSearchResults(results, e.target.value);
		}, 200);
	});

	userSearchInput?.addEventListener('focus', () => {
		const results = searchUsers(userSearchInput.value);
		renderUserSearchResults(results, userSearchInput.value);
	});

	document.addEventListener('click', (e) => {
		if (!e.target.closest('.user-search-container')) {
			userSearchResults?.classList.remove('show');
		}
	});

	clearUserBtn?.addEventListener('click', clearUserSelection);
	cancelNewUserBtn?.addEventListener('click', clearUserSelection);

	// ==================== BOOK SELECTION ====================
	const loadBooks = async () => {
		try {
			console.log('Loading books from:', `${API_BASE}/books`);
			const res = await fetch(`${API_BASE}/books`);
			
			if (!res.ok) {
				throw new Error(`HTTP ${res.status}`);
			}
			
			const data = await res.json();
			console.log('Books API response:', data);
			
			// Handle different response structures
			let books = [];
			if (Array.isArray(data)) {
				books = data;
			} else if (data.data && Array.isArray(data.data)) {
				books = data.data;
			} else if (data.books && Array.isArray(data.books)) {
				books = data.books;
			}
			
			// Filter: not deleted, is_rental = 1, stock > 0
			allBooks = books.filter(b => !b.deleted_at && Number(b.is_rental) === 1 && Number(b.stock) > 0);
			console.log('Books loaded (available for rental):', allBooks.length);
			
		} catch (e) {
			console.error('Error loading books:', e);
			allBooks = [];
		}
	};

	const renderBookSearchResults = (books) => {
		console.log('Rendering books:', books.length);
		
		if (!books || books.length === 0) {
			bookSearchResults.innerHTML = '<div class="text-center text-muted py-4"><i class="bi bi-inbox me-2"></i>No books available for rental.</div>';
			return;
		}
		
		bookSearchResults.innerHTML = books.map(book => {
			const isAlreadySelected = selectedBooks.some(b => b.id === book.id);
			const disabledClass = isAlreadySelected ? 'opacity-50' : '';
			const disabledAttr = isAlreadySelected ? 'style="pointer-events:none;"' : '';
			const coverUrl = getCoverImageUrl(book.cover_image);
			const coverCandidates = getCoverCandidates(book.cover_image);
			const dataSrcs = coverCandidates.map(u => escapeHtml(u)).join('||');
			
			return `
				<div class="book-search-item d-flex align-items-center p-2 border-bottom ${disabledClass}" 
				     data-book-id="${book.id}" ${disabledAttr}
				     style="cursor: ${isAlreadySelected ? 'not-allowed' : 'pointer'};">
					<img src="${escapeHtml(coverUrl)}" 
					     data-srcs="${dataSrcs}" 
					     alt="${escapeHtml(book.title)}" 
					     class="me-3" 
					     style="width:50px; height:70px; object-fit:cover; border-radius:4px; border:1px solid #ddd;"
					     onerror="window.imgFallback(this)">
					<div class="flex-grow-1">
						<strong>${escapeHtml(book.title)}</strong><br>
						<small class="text-muted">${escapeHtml(book.author || 'Unknown Author')} | Stock: ${book.stock}</small>
					</div>
					${isAlreadySelected ? '<span class="badge bg-secondary">Selected</span>' : ''}
				</div>
			`;
		}).join('');

		initImages(bookSearchResults);

		bookSearchResults.querySelectorAll('.book-search-item:not(.opacity-50)').forEach(item => {
			item.addEventListener('click', () => {
				const bookId = parseInt(item.dataset.bookId);
				addBookToSelection(bookId);
			});
		});
	};

	const addBookToSelection = (bookId) => {
		const book = allBooks.find(b => b.id === bookId);
		if (!book) return;
		if (selectedBooks.some(b => b.id === bookId)) {
			alert('This book is already selected.');
			return;
		}
		if (selectedBooks.length >= MAX_BOOKS) {
			alert(`Maximum ${MAX_BOOKS} books allowed per rental.`);
			return;
		}
		
		const startDate = getCurrentDateTime();
		const dueDate = document.getElementById('dueDate').value;
		const endDate = dueDate ? dueDate.replace('T', ' ') + ':00' : null;
		
		selectedBooks.push({ 
			...book, 
			quantity: 1,
			start_date: startDate,
			end_date: endDate
		});
		renderSelectedBooks();
		bookSearchModal.hide();
		updateAddBookButton();
	};

	const removeBookFromSelection = (bookId) => {
		selectedBooks = selectedBooks.filter(b => b.id !== bookId);
		renderSelectedBooks();
		updateAddBookButton();
	};

	const renderSelectedBooks = () => {
		if (selectedBooks.length === 0) {
			booksEmptyState.style.display = 'block';
			const cards = selectedBooksContainer.querySelectorAll('.selected-book-card');
			cards.forEach(c => c.remove());
			return;
		}
		booksEmptyState.style.display = 'none';

		const dueDate = document.getElementById('dueDate').value;
		const endDate = dueDate ? dueDate.replace('T', ' ') + ':00' : null;
		selectedBooks.forEach(book => { book.end_date = endDate; });

		const canRemove = selectedBooks.length > 1;

		let html = '';
		selectedBooks.forEach((book) => {
			const coverUrl = getCoverImageUrl(book.cover_image);
			const coverCandidates = getCoverCandidates(book.cover_image);
			const dataSrcs = coverCandidates.map(u => escapeHtml(u)).join('||');
			
			html += `
				<div class="selected-book-card mb-2">
					<div class="d-flex align-items-start">
						<img src="${escapeHtml(coverUrl)}" 
							 data-srcs="${dataSrcs}" 
							 width="80" height="110" loading="lazy"
							 class="book-cover me-3" 
							 alt="${escapeHtml(book.title)}" 
							 style="object-fit:cover; border-radius:4px; border:1px solid #ddd;"
							 onerror="window.imgFallback(this)">
						<div class="flex-grow-1">
							<h6 class="mb-1">${escapeHtml(book.title)}</h6>
							<div class="small text-muted mb-2">
								<div><strong>ISBN:</strong> ${escapeHtml(book.isbn || 'N/A')}</div>
								<div><strong>Author:</strong> ${escapeHtml(book.author || 'N/A')}</div>
							</div>
						</div>
						<button type="button" class="btn btn-sm btn-outline-danger" data-book-id="${book.id}" ${!canRemove ? 'disabled' : ''}>
							<i class="bi bi-trash"></i>
						</button>
					</div>
				</div>
			`;
		});
		
		const existingCards = selectedBooksContainer.querySelectorAll('.selected-book-card');
		existingCards.forEach(c => c.remove());
		booksEmptyState.insertAdjacentHTML('beforebegin', html);

		selectedBooksContainer.querySelectorAll('.btn-outline-danger').forEach(btn => {
			btn.addEventListener('click', (e) => {
				e.preventDefault();
				const bookId = parseInt(btn.dataset.bookId);
				if (selectedBooks.length <= 1) {
					alert('Cannot remove - at least 1 book is required.');
					return;
				}
				if (confirm('Remove this book?')) {
					removeBookFromSelection(bookId);
				}
			});
		});

		initImages(selectedBooksContainer);
		updateAddBookButton();
	};

	document.getElementById('dueDate')?.addEventListener('change', () => {
		if (selectedBooks.length > 0) renderSelectedBooks();
	});

	const updateAddBookButton = () => {
		if (!btnAddBook) return;
		if (selectedBooks.length >= MAX_BOOKS) {
			btnAddBook.disabled = true;
			btnAddBook.innerHTML = `<i class="bi bi-plus-lg me-1"></i>Maximum ${MAX_BOOKS} books`;
		} else {
			btnAddBook.disabled = false;
			btnAddBook.innerHTML = '<i class="bi bi-plus-lg me-1"></i>Add Book';
		}
	};

	// Add Book button click - show modal with all books
	btnAddBook?.addEventListener('click', async () => {
		console.log('Add Book clicked');
		
		if (selectedBooks.length >= MAX_BOOKS) {
			alert(`Maximum ${MAX_BOOKS} books allowed.`);
			return;
		}
		
		bookSearchInput.value = '';
		
		// Show loading state
		bookSearchResults.innerHTML = '<div class="text-center py-4"><div class="spinner-border spinner-border-sm me-2"></div>Loading books...</div>';
		
		// Show modal
		bookSearchModal.show();
		
		// If books not loaded yet, load them
		if (allBooks.length === 0) {
			await loadBooks();
		}
		
		// Render all books
		renderBookSearchResults(allBooks);
		
		setTimeout(() => bookSearchInput.focus(), 300);
	});

	// Book search input - filter loaded books
	bookSearchInput?.addEventListener('input', (e) => {
		const query = e.target.value.toLowerCase().trim();
		const filtered = query 
			? allBooks.filter(b => 
				b.title?.toLowerCase().includes(query) ||
				b.author?.toLowerCase().includes(query) ||
				b.isbn?.toLowerCase().includes(query)
			)
			: allBooks;
		renderBookSearchResults(filtered);
	});

	// ==================== FORM SUBMIT ====================
	const createNewUser = async () => {
		const name = newUserName.value.trim();
		const username = newUserUsername.value.trim();
		const email = newUserEmail.value.trim();
		const age = newUserAge.value ? parseInt(newUserAge.value) : null;
		const location = newUserLocation.value.trim();
		const note = newUserNote.value.trim();

		if (!name) throw new Error('User name is required');
		if (!username) throw new Error('Username is required');
		if (!email) throw new Error('User email is required');

		const res = await fetch(`${API_BASE}/users`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ name, username, email, age, location: location || null, note: note || null })
		});
		const data = await res.json();
		if (!res.ok || data.error) throw new Error(data.error || 'Failed to create user');
		
		const newUserId = data.data?.id || data.id;
		if (!newUserId) throw new Error('User created but ID not returned');
		
		return { id: newUserId, name, email };
	};

	form.addEventListener('submit', async (e) => {
		e.preventDefault();

		let userId = userIdInput.value;

		if (isCreatingNewUser) {
			try {
				const newUser = await createNewUser();
				userId = newUser.id;
				console.log('Created new user with ID:', userId);
			} catch (err) {
				alert('Error creating user: ' + err.message);
				return;
			}
		}

		if (!userId) {
			alert('Please select a user or create a new one.');
			userSearchInput?.focus();
			return;
		}

		if (selectedBooks.length === 0) {
			alert('Please add at least one book.');
			return;
		}

		const dueDate = document.getElementById('dueDate').value;
		if (!dueDate) {
			alert('Please select a due date.');
			return;
		}

		const btn = form.querySelector('button[type="submit"]');
		btn.disabled = true;
		btn.textContent = 'Creating...';

		try {
			const items = selectedBooks.map(b => ({
				book_id: b.id,
				quantity: b.quantity || 1,
				start_date: b.start_date,
				end_date: b.end_date
			}));

			const payload = {
				user_id: parseInt(userId),
				rental_date: new Date().toISOString().slice(0, 19).replace('T', ' '),
				due_date: dueDate.replace('T', ' ') + ':00',
				status: 'active',
				notes: document.getElementById('notes').value.trim() || null,
				items: items
			};

			console.log('Sending payload:', JSON.stringify(payload, null, 2));

			const res = await fetch(`${API_BASE}/rentals`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});

			const data = await res.json();
			console.log('Response:', data);

			if (!res.ok || data.error) {
				throw new Error(data.error || data.message || 'Failed to create rental');
			}

			alert('Rental created successfully!');
			window.location.href = 'index-rental.html?created=1';
		} catch (err) {
			console.error('Error:', err);
			alert('Error: ' + err.message);
		} finally {
			btn.disabled = false;
			btn.textContent = 'Create Rental';
		}
	});

	// ==================== INITIALIZE ====================
	console.log('Initializing create-rental page...');
	loadUsers();
	loadBooks();
	updateAddBookButton();
})();
