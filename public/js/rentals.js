// Rentals management module - Using Go Backend
const API_BASE = 'http://localhost:8080/api/rentals';

let currentPage = 1;
let perPage = 10;
let sortField = 'id';
let sortDir = 'desc';
let searchQuery = '';
let statusFilter = '';
let selectedIds = new Set();
let allRentalIds = []; // IDs on current page only
let totalRecords = 0; // Total records in database

function escapeHtml(text) {
    if (!text) return '';
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Lấy tên sách từ items array với ảnh
function getBookTitles(rental) {
    if (!rental.items || !Array.isArray(rental.items) || rental.items.length === 0) {
        return '<span class="text-muted">No books</span>';
    }
    
    if (rental.items.length === 1) {
        const item = rental.items[0];
        const title = escapeHtml(item.book_title || item.title || 'Unknown Book');
        const coverImage = item.cover_image || item.book_cover || '';
        const coverUrl = getCoverImageUrl(coverImage);
        
        return `
            <div class="d-flex align-items-center gap-2">
                
                <span>${title}</span>
            </div>
        `;
    }
    
    // Multiple books
    const titles = rental.items.map(item => escapeHtml(item.book_title || item.title || 'Unknown Book'));
    const firstItem = rental.items[0];
    const coverImage = firstItem.cover_image || firstItem.book_cover || '';
    const coverUrl = getCoverImageUrl(coverImage);
    
    return `
        <div class="d-flex align-items-center gap-2">
            
            <div>
                <div>${titles.slice(0, 2).join(', ')}</div>
                ${titles.length > 2 ? `<span class="badge bg-secondary">+${titles.length - 2} more</span>` : ''}
            </div>
        </div>
    `;
}

// Helper function to get cover image URL
function getCoverImageUrl(cover) {
    if (!cover) return 'https://via.placeholder.com/40x55?text=No+Cover';
    
    const s = String(cover).trim();
    
    // Already full URL
    if (/^https?:\/\//i.test(s)) {
        return s;
    }
    
    // Protocol-relative URL
    if (s.startsWith('//')) {
        return window.location.protocol + s;
    }
    
    // Relative path
    const raw = s.replace(/^\/+/, '');
    
    // Try common paths
    const possiblePaths = [
        `${window.location.origin}/uploads/books/${raw}`,
        `${window.location.origin}/uploads/${raw}`,
        `${window.location.origin}/${raw}`
    ];
    
    return possiblePaths[0];
}

async function fetchRentals() {
    try {
        const params = new URLSearchParams({
            page: currentPage,
            per_page: perPage,
            q: searchQuery,
            status: statusFilter
        });
        
        const url = `${API_BASE}?${params}`;
        console.log('Fetching from:', url);
        
        const response = await fetch(url);
        const result = await response.json();
        
        console.log('API Response:', result);
        
        if (result.error) {
            console.error('API Error:', result.error);
            document.getElementById('tbody').innerHTML = 
                `<tr><td colspan="9" class="text-center text-danger">Error: ${result.error}</td></tr>`;
            return;
        }
        
        const rentals = result.data || [];
        const meta = result.meta || {};
        
        totalRecords = meta.total || 0;
        allRentalIds = rentals.map(r => String(r.id));
        
        // Keep only valid selected IDs
        // Don't clear selection when changing pages
        
        renderTable(rentals);
        renderPagination(meta);
        updateSelectAllState();
    } catch (error) {
        console.error('Fetch error:', error);
        document.getElementById('tbody').innerHTML = 
            `<tr><td colspan="9" class="text-center text-danger">
                Error: ${escapeHtml(error.message)}<br>
                <small>Make sure Go server is running on port 8080</small>
            </td></tr>`;
    }
}

// Fetch all rental IDs from server
async function fetchAllRentalIds() {
    try {
        const params = new URLSearchParams({ 
            q: searchQuery,
            status: statusFilter 
        });
        const response = await fetch(`${API_BASE}/ids?${params}`);
        const result = await response.json();
        return (result.ids || []).map(id => String(id));
    } catch (error) {
        console.error('Error fetching all rental IDs:', error);
        return [];
    }
}

function getStatusBadge(status) {
    const badges = {
        'active': '<span class="badge bg-success">Active</span>',
        'overdue': '<span class="badge bg-danger">Overdue</span>',
        'returned': '<span class="badge bg-secondary">Returned</span>'
    };
    return badges[status] || `<span class="badge bg-secondary">${status || ''}</span>`;
}

function formatDate(dateStr) {
    if (!dateStr) return '-';
    const date = new Date(dateStr);
    if (isNaN(date.getTime())) return '-';
    
    const day = String(date.getDate()).padStart(2, '0');
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const year = date.getFullYear();
    const hours = String(date.getHours()).padStart(2, '0');
    const minutes = String(date.getMinutes()).padStart(2, '0');
    
    return `${hours}:${minutes} ${day}/${month}/${year}`;
}

function formatDateOnly(dateStr) {
    if (!dateStr) return '-';
    const date = new Date(dateStr);
    if (isNaN(date.getTime())) return '-';
    
    const day = String(date.getDate()).padStart(2, '0');
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const year = date.getFullYear();
    
    return `${day}/${month}/${year}`;
}

function renderTable(rentals) {
    const tbody = document.getElementById('tbody');
    
    if (!rentals || rentals.length === 0) {
        tbody.innerHTML = '<tr><td colspan="9" class="text-center text-muted py-5">Không có dữ liệu.</td></tr>';
        return;
    }
    
    tbody.innerHTML = rentals.map(r => {
        const isActive = r.status === 'active';
        const isReturned = r.status === 'returned';
        const isOverdue = r.status === 'overdue';
        
        // Lấy tên sách từ items
        const bookTitles = getBookTitles(r);
        
        return `
        <tr data-id="${r.id ?? ''}" style="cursor: pointer;">
            <td style="width: 40px;"><input type="checkbox" data-id="${r.id ?? ''}" ${selectedIds.has(String(r.id)) ? 'checked' : ''} onclick="event.stopPropagation();"></td>
            <td>${r.id}</td>
            <td>
                <div>${escapeHtml(r.user_name ?? '')}</div>
                <small class="text-muted">${escapeHtml(r.user_email ?? '')}</small>
            </td>
            <td>${bookTitles}</td>
            <td>${formatDate(r.rental_date)}</td>
            <td>${formatDateOnly(r.due_date)}</td>
            <td>${formatDate(r.return_date)}</td>
            <td>${getStatusBadge(r.status)}</td>
            <td onclick="event.stopPropagation();">
                ${isActive ? `
                    <div class="d-flex flex-column gap-1">
                        <button class="btn-return btn btn-sm btn-outline-success d-inline-flex align-items-center justify-content-center w-100" data-id="${r.id ?? ''}" title="Return" aria-label="Return">
                            Return
                        </button>
                        <div class="d-flex gap-1">
                            <a href="update-rental.html?id=${encodeURIComponent(r.id)}" class="btn-edit btn btn-sm btn-outline-primary d-inline-flex align-items-center justify-content-center flex-fill" data-id="${r.id ?? ''}" title="Edit" aria-label="Edit">
                                <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" fill="currentColor" viewBox="0 0 16 16"><path d="M12.146.146a.5.5 0 0 1 .708 0l3 3a.5.5 0 0 1 0 .708l-9.5 9.5a.5.5 0 0 1-.168.11l-5 2a.5.5 0 0 1-.65-.65l2-5a.5.5 0 0 1 .11-.168zM11.207 2.5 13.5 4.793 14.793 3.5 12.5 1.207zM12.5 5.5 10.207 3.207 4 9.414V11h1.586z"/></svg>
                            </a>
                            <a href="details-rental.html?id=${encodeURIComponent(r.id)}" class="btn-view btn btn-sm btn-outline-info d-inline-flex align-items-center justify-content-center flex-fill" data-id="${r.id ?? ''}" title="View Details" aria-label="View Details">
                                <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" fill="currentColor" viewBox="0 0 16 16"><path d="M16 8s-3-5.5-8-5.5S0 8 0 8s3 5.5 8 5.5S16 8 16 8M1.173 8a13 13 0 0 1 1.66-2.043C4.12 4.668 5.88 3.5 8 3.5s3.879 1.168 5.168 2.457A13 13 0 0 1 14.828 8q-.086.13-.195.288c-.335.48-.83 1.12-1.465 1.755C11.879 11.332 10.119 12.5 8 12.5s-3.879-1.168-5.168-2.457A13 13 0 0 1 1.172 8z"/><path d="M8 5.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5M4.5 8a3.5 3.5 0 1 1 7 0 3.5 3.5 0 0 1-7 0"/></svg>
                            </a>
                        </div>
                    </div>
                ` : isReturned ? `
                    <a href="details-rental.html?id=${encodeURIComponent(r.id)}" class="btn-view btn btn-sm btn-outline-info d-inline-flex align-items-center justify-content-center w-100" data-id="${r.id ?? ''}" title="View Details" aria-label="View Details">
                        <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" fill="currentColor" viewBox="0 0 16 16"><path d="M16 8s-3-5.5-8-5.5S0 8 0 8s3 5.5 8 5.5S16 8 16 8M1.173 8a13 13 0 0 1 1.66-2.043C4.12 4.668 5.88 3.5 8 3.5s3.879 1.168 5.168 2.457A13 13 0 0 1 14.828 8q-.086.13-.195.288c-.335.48-.83 1.12-1.465 1.755C11.879 11.332 10.119 12.5 8 12.5s-3.879-1.168-5.168-2.457A13 13 0 0 1 1.172 8z"/><path d="M8 5.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5M4.5 8a3.5 3.5 0 1 1 7 0 3.5 3.5 0 0 1-7 0"/></svg>
                    </a>
                ` : isOverdue ? `
                    <div class="d-flex gap-1">
                        <a href="update-rental.html?id=${encodeURIComponent(r.id)}" class="btn-edit btn btn-sm btn-outline-primary d-inline-flex align-items-center justify-content-center flex-fill" data-id="${r.id ?? ''}" title="Edit" aria-label="Edit">
                            <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" fill="currentColor" viewBox="0 0 16 16"><path d="M12.146.146a.5.5 0 0 1 .708 0l3 3a.5.5 0 0 1 0 .708l-9.5 9.5a.5.5 0 0 1-.168.11l-5 2a.5.5 0 0 1-.65-.65l2-5a.5.5 0 0 1 .11-.168zM11.207 2.5 13.5 4.793 14.793 3.5 12.5 1.207zM12.5 5.5 10.207 3.207 4 9.414V11h1.586z"/></svg>
                        </a>
                        <a href="details-rental.html?id=${encodeURIComponent(r.id)}" class="btn-view btn btn-sm btn-outline-info d-inline-flex align-items-center justify-content-center flex-fill" data-id="${r.id ?? ''}" title="View Details" aria-label="View Details">
                            <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" fill="currentColor" viewBox="0 0 16 16"><path d="M16 8s-3-5.5-8-5.5S0 8 0 8s3 5.5 8 5.5S16 8 16 8M1.173 8a13 13 0 0 1 1.66-2.043C4.12 4.668 5.88 3.5 8 3.5s3.879 1.168 5.168 2.457A13 13 0 0 1 14.828 8q-.086.13-.195.288c-.335.48-.83 1.12-1.465 1.755C11.879 11.332 10.119 12.5 8 12.5s-3.879-1.168-5.168-2.457A13 13 0 0 1 1.172 8z"/><path d="M8 5.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5M4.5 8a3.5 3.5 0 1 1 7 0 3.5 3.5 0 0 1-7 0"/></svg>
                        </a>
                    </div>
                ` : ''}
            </td>
        </tr>
    `}).join('');
    
    attachRowEvents();
}

function attachRowEvents() {
    document.querySelectorAll('#tbody input[type="checkbox"]').forEach(cb => {
        cb.addEventListener('change', (e) => {
            const id = String(e.target.dataset.id);
            if (e.target.checked) {
                selectedIds.add(id);
            } else {
                selectedIds.delete(id);
            }
            updateSelectAllState();
        });
    });
    
    // Return button event - SỬA: gọi returnRental function
    document.querySelectorAll('.btn-return').forEach(btn => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation();
            returnRental(btn.dataset.id);
        });
    });
    
    // Click row to view details
    document.querySelectorAll('#tbody tr[data-id]').forEach(row => {
        row.addEventListener('click', (e) => {
            if (e.target.closest('input, button, a')) return;
            window.location.href = `details-rental.html?id=${row.dataset.id}`;
        });
    });
}

// Make returnRental global - SỬA: fix logic
window.returnRental = async function(id) {
    if (!confirm('Confirm return this rental?')) return;
    
    console.log('Returning rental ID:', id);
    
    try {
        // Format Vietnam datetime
        const now = new Date();
        const vnTime = new Date(now.toLocaleString('en-US', { timeZone: 'Asia/Ho_Chi_Minh' }));
        const year = vnTime.getFullYear();
        const month = String(vnTime.getMonth() + 1).padStart(2, '0');
        const day = String(vnTime.getDate()).padStart(2, '0');
        const hours = String(vnTime.getHours()).padStart(2, '0');
        const minutes = String(vnTime.getMinutes()).padStart(2, '0');
        const seconds = String(vnTime.getSeconds()).padStart(2, '0');
        const returnDate = `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`;
        
        console.log('Return date:', returnDate);
        
        const response = await fetch(API_BASE, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ 
                id: parseInt(id),
                status: 'returned',
                return_date: returnDate
            })
        });
        
        if (!response.ok) {
            throw new Error(`HTTP ${response.status}`);
        }
        
        const result = await response.json();
        console.log('Return result:', result);
        
        if (result.error) {
            throw new Error(result.error);
        }
        
        alert('Rental returned successfully!');
        fetchRentals(); // Reload table
    } catch (error) {
        console.error('Return error:', error);
        alert('Failed to return rental: ' + error.message);
    }
}

// Export CSV - Export selected or all
async function exportCSV() {
    console.log('=== Export Rentals CSV ===');
    console.log('selectedIds:', selectedIds);
    console.log('selectedIds.size:', selectedIds.size);
    
    if (selectedIds.size === 0) {
        alert('Please select at least one rental to export.');
        return;
    }
    
    // Convert Set to Array and ensure they are numbers (not strings)
    const idsArray = Array.from(selectedIds).map(id => parseInt(id));
    console.log('idsArray:', idsArray);
    
    // Build URL with IDs
    const idsString = idsArray.join(',');
    const url = `${API_BASE}/export?ids=${idsString}`;
    
    console.log('IDs string:', idsString);
    console.log('Export URL:', url);
    
    window.location.href = url;
}

// Import CSV
async function importCSV(file) {
    const formData = new FormData();
    formData.append('file', file);
    
    try {
        const response = await fetch(`${API_BASE}/import`, {
            method: 'POST',
            body: formData
        });
        
        const result = await response.json();
        
        if (result.error) {
            alert('Import failed: ' + result.error);
            return;
        }
        
        let message = `Import completed!\n`;
        message += `- New records: ${result.imported || 0}\n`;
        message += `- Updated records: ${result.updated || 0}\n`;
        message += `- Failed: ${result.failed || 0}`;
        
        alert(message);
        fetchRentals();
    } catch (error) {
        console.error('Import error:', error);
        alert('Failed to import CSV: ' + error.message);
    }
}

function updateSelectAllState() {
    const selectAllEl = document.getElementById('selectAll');
    const selectedCountEl = document.getElementById('selectedCount');
    const btnDeleteSelected = document.getElementById('btnDeleteSelected');
    
    if (selectAllEl) {
        if (totalRecords === 0) {
            selectAllEl.checked = false;
            selectAllEl.indeterminate = false;
        } else if (selectedIds.size === totalRecords) {
            selectAllEl.checked = true;
            selectAllEl.indeterminate = false;
        } else if (selectedIds.size > 0) {
            selectAllEl.checked = false;
            selectAllEl.indeterminate = true;
        } else {
            selectAllEl.checked = false;
            selectAllEl.indeterminate = false;
        }
    }
    
    if (selectedCountEl) {
        selectedCountEl.textContent = `Selected: ${selectedIds.size} / ${totalRecords}`;
    }
    
    if (btnDeleteSelected) {
        btnDeleteSelected.style.display = selectedIds.size > 0 ? 'inline-block' : 'none';
    }
    
    // Update checkboxes on current page
    document.querySelectorAll('#tbody input[type="checkbox"]').forEach(cb => {
        cb.checked = selectedIds.has(String(cb.dataset.id));
    });
}

function renderPagination(meta) {
    const paginationEl = document.getElementById('pagination');
    if (!paginationEl) return;

    const currentPageNum = meta.current_page || currentPage;
    const lastPage = meta.last_page || 1;
    
    if (lastPage <= 1) {
        paginationEl.innerHTML = '';
        return;
    }
    
    let html = '';
    
    // Previous button
    if (currentPageNum > 1) {
        html += `<button class="btn btn-sm btn-outline-primary" data-page="${currentPageNum - 1}">Previous</button>`;
    }
    
    // Page numbers with ellipsis
    for (let i = 1; i <= lastPage; i++) {
        if (i === currentPageNum) {
            html += `<button class="btn btn-sm btn-primary active" disabled>${i}</button>`;
        } else if (Math.abs(i - currentPageNum) <= 2 || i === 1 || i === lastPage) {
            html += `<button class="btn btn-sm btn-outline-primary" data-page="${i}">${i}</button>`;
        } else if (Math.abs(i - currentPageNum) === 3) {
            html += `<button class="btn btn-sm btn-outline-secondary" disabled>...</button>`;
        }
    }
    
    // Next button
    if (currentPageNum < lastPage) {
        html += `<button class="btn btn-sm btn-outline-primary" data-page="${currentPageNum + 1}">Next</button>`;
    }
    
    paginationEl.innerHTML = html;
    
    // Attach click events
    paginationEl.querySelectorAll('[data-page]').forEach(btn => {
        btn.addEventListener('click', () => {
            currentPage = parseInt(btn.dataset.page);
            fetchRentals();
        });
    });
}

function initRentalManagement() {
    console.log('Initializing rental management with Go backend...');
    
    const searchEl = document.getElementById('search');
    const perPageEl = document.getElementById('perPage');
    const statusFilterEl = document.getElementById('statusFilter');
    
    if (!searchEl || !perPageEl) {
        console.log('Elements not ready, retrying...');
        setTimeout(initRentalManagement, 200);
        return;
    }

    let debounceId;
    searchEl.addEventListener('input', (e) => {
        clearTimeout(debounceId);
        debounceId = setTimeout(() => {
            searchQuery = e.target.value.trim();
            currentPage = 1;
            fetchRentals();
        }, 300);
    });

    perPageEl.addEventListener('change', (e) => {
        perPage = parseInt(e.target.value);
        currentPage = 1;
        fetchRentals();
    });

    statusFilterEl?.addEventListener('change', (e) => {
        statusFilter = e.target.value;
        currentPage = 1;
        fetchRentals();
    });

    document.getElementById('btnRefresh')?.addEventListener('click', () => {
        searchEl.value = '';
        searchQuery = '';
        statusFilter = '';
        if (statusFilterEl) statusFilterEl.value = '';
        currentPage = 1;
        selectedIds.clear();
        fetchRentals();
    });

    // Updated Select All - fetch all IDs from all pages
    document.getElementById('selectAll')?.addEventListener('change', async (e) => {
        if (e.target.checked) {
            // Fetch all IDs from server
            e.target.disabled = true;
            const allIds = await fetchAllRentalIds();
            allIds.forEach(id => selectedIds.add(id));
            e.target.disabled = false;
        } else {
            selectedIds.clear();
        }
        updateSelectAllState();
    });

    document.getElementById('btnDeleteSelected')?.addEventListener('click', async () => {
        const ids = Array.from(selectedIds);
        if (!ids.length) {
            alert('Please select at least one rental.');
            return;
        }
        if (!confirm(`Delete ${ids.length} selected rental(s)?`)) return;
        
        try {
            const response = await fetch(API_BASE, {
                method: 'DELETE',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ ids: ids.map(id => parseInt(id)) })
            });
            
            const result = await response.json();
            if (result.error) {
                alert('Error: ' + result.error);
                return;
            }
            selectedIds.clear();
            fetchRentals();
        } catch (error) {
            console.error('Bulk delete error:', error);
            alert('Failed to delete rentals');
        }
    });

    document.getElementById('btnAdd')?.addEventListener('click', () => {
        window.location.href = 'create-rental.html';
    });

    document.getElementById('btnExportExcel')?.addEventListener('click', exportCSV);

    // Import CSV
    const importInput = document.createElement('input');
    importInput.type = 'file';
    importInput.accept = '.csv';
    importInput.style.display = 'none';
    document.body.appendChild(importInput);

    importInput.addEventListener('change', (e) => {
        if (e.target.files.length > 0) {
            importCSV(e.target.files[0]);
            e.target.value = '';
        }
    });

    document.getElementById('btnImportCSV')?.addEventListener('click', () => {
        importInput.click();
    });

    fetchRentals();
}

if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initRentalManagement);
} else {
    initRentalManagement();
}
