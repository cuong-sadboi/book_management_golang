// Books management module - Using Go Backend
const API_HOST = `${window.location.protocol}//${window.location.hostname}:8080`;
const API_BASE = `${API_HOST}/api/books`;

let currentPage = 1;
let perPage = 10;
let sortField = 'id';
let sortDir = 'desc';
let searchQuery = '';
let selectedIds = new Set();
let totalRecords = 0; // Track total records

async function fetchBooks() {
    try {
        const params = new URLSearchParams({
            page: currentPage,
            per_page: perPage,
            sort: sortField,
            dir: sortDir,
            q: searchQuery
        });
        
        const url = `${API_BASE}?${params}`;
        console.log('Fetching from:', url);
        
        const response = await fetch(url);
        const result = await response.json();
        
        if (result.error) {
            console.error('API Error:', result.error);
            document.getElementById('tbody').innerHTML = 
                `<tr><td colspan="13" class="text-center text-danger">Error: ${result.error}</td></tr>`;
            return;
        }
        
        totalRecords = result.meta?.total || 0;
        renderTable(result.data);
        renderPagination(result.meta);
        updateSelectedCount();
    } catch (error) {
        console.error('Fetch error:', error);
        document.getElementById('tbody').innerHTML = 
            '<tr><td colspan="13" class="text-center text-danger">Error loading data. Make sure Go server is running on port 8080.</td></tr>';
    }
}

function renderTable(books) {
    const tbody = document.getElementById('tbody');
    
    if (!books || books.length === 0) {
        tbody.innerHTML = '<tr><td colspan="13" class="text-center">No data found</td></tr>';
        return;
    }
    
    tbody.innerHTML = books.map(book => `
        <tr>
            <td><input type="checkbox" class="row-checkbox" data-id="${book.id}" ${selectedIds.has(book.id) ? 'checked' : ''}></td>
            <td>${book.isbn || ''}</td>
            <td>${book.title || ''}</td>
            <td>${book.author || ''}</td>
            <td>${book.publisher || ''}</td>
            <td>${book.year || ''}</td>
            <td>${book.genre || ''}</td>
            <td>${book.price || 0}</td>
            <td>${book.stock || 0}</td>
            <td>${book.status || ''}</td>
            <td>${book.is_rental ? 'Yes' : 'No'}</td>
            <td>${book.shelf_location || ''}</td>
                <td>
                    <div class="d-flex gap-1">
                        <button class="btn-edit btn btn-sm btn-outline-primary d-inline-flex align-items-center justify-content-center" data-id="${book.id ?? ''}" title="Edit">
                            <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" fill="currentColor" viewBox="0 0 16 16"><path d="M12.146.146a.5.5 0 0 1 .708 0l3 3a.5.5 0 0 1 0 .708l-9.5 9.5a.5.5 0 0 1-.168.11l-5 2a.5.5 0 0 1-.65-.65l2-5a.5.5 0 0 1 .11-.168zM11.207 2.5 13.5 4.793 14.793 3.5 12.5 1.207zM12.5 5.5 10.207 3.207 4 9.414V11h1.586z"/></svg>
                        </button>
                        <a href="details.html?id=${encodeURIComponent(book.id)}" class="btn-view btn btn-sm btn-outline-info d-inline-flex align-items-center justify-content-center" title="View Details">
                            <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" fill="currentColor" viewBox="0 0 16 16"><path d="M16 8s-3-5.5-8-5.5S0 8 0 8s3 5.5 8 5.5S16 8 16 8M1.173 8a13 13 0 0 1 1.66-2.043C4.12 4.668 5.88 3.5 8 3.5s3.879 1.168 5.168 2.457A13 13 0 0 1 14.828 8q-.086.13-.195.288c-.335.48-.83 1.12-1.465 1.755C11.879 11.332 10.119 12.5 8 12.5s-3.879-1.168-5.168-2.457A13 13 0 0 1 1.172 8z"/><path d="M8 5.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5M4.5 8a3.5 3.5 0 1 1 7 0 3.5 3.5 0 0 1-7 0"/></svg>
                        </a>
                    </div>
                </td>
        </tr>
    `).join('');
    
    attachRowEvents();
    updateSelectedCount();
}

function renderPagination(meta) {
    const pagination = document.getElementById('pagination');
    const { current_page, last_page } = meta;
    
    let html = '';
    
    if (current_page > 1) {
        html += `<button class="btn btn-sm btn-outline-primary" data-page="${current_page - 1}">Previous</button>`;
    }
    
    for (let i = 1; i <= last_page; i++) {
        if (i === current_page) {
            html += `<button class="btn btn-sm btn-primary" disabled>${i}</button>`;
        } else if (Math.abs(i - current_page) <= 2 || i === 1 || i === last_page) {
            html += `<button class="btn btn-sm btn-outline-primary" data-page="${i}">${i}</button>`;
        } else if (Math.abs(i - current_page) === 3) {
            html += `<button class="btn btn-sm btn-outline-secondary" disabled>...</button>`;
        }
    }
    
    if (current_page < last_page) {
        html += `<button class="btn btn-sm btn-outline-primary" data-page="${current_page + 1}">Next</button>`;
    }
    
    pagination.innerHTML = html;
    
    pagination.querySelectorAll('[data-page]').forEach(btn => {
        btn.addEventListener('click', () => {
            currentPage = parseInt(btn.dataset.page);
            fetchBooks();
        });
    });
}

function attachRowEvents() {
    document.querySelectorAll('.row-checkbox').forEach(cb => {
        cb.addEventListener('change', (e) => {
            const id = parseInt(e.target.dataset.id);
            if (e.target.checked) {
                selectedIds.add(id);
            } else {
                selectedIds.delete(id);
            }
            updateSelectedCount();
        });
    });
    
    document.querySelectorAll('.btn-edit').forEach(btn => {
        btn.addEventListener('click', () => {
            window.location.href = `update.html?id=${btn.dataset.id}`;
        });
    });
    
    document.querySelectorAll('.btn-delete').forEach(btn => {
        btn.addEventListener('click', () => deleteBook(btn.dataset.id));
    });
}

function updateSelectedCount() {
    const selectedCountEl = document.getElementById('selectedCount');
    const btnDeleteSelected = document.getElementById('btnDeleteSelected');
    const selectAllEl = document.getElementById('selectAll');
    
    if (selectedCountEl) {
        selectedCountEl.textContent = `Selected: ${selectedIds.size} / ${totalRecords}`;
    }
    
    if (btnDeleteSelected) {
        btnDeleteSelected.style.display = selectedIds.size > 0 ? 'inline-block' : 'none';
    }
    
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
    
    // Update checkboxes on current page
    document.querySelectorAll('.row-checkbox').forEach(cb => {
        cb.checked = selectedIds.has(parseInt(cb.dataset.id));
    });
}

// Fetch all IDs from server
async function fetchAllBookIds() {
    try {
        const params = new URLSearchParams({ q: searchQuery });
        const response = await fetch(`${API_BASE}/ids?${params}`);
        const result = await response.json();
        return result.ids || [];
    } catch (error) {
        console.error('Error fetching all IDs:', error);
        return [];
    }
}

async function deleteBook(id) {
    if (!confirm('Are you sure you want to delete this book?')) return;
    
    try {
        const response = await fetch(API_BASE, {
            method: 'DELETE',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ id: parseInt(id) })
        });
        
        await response.json();
        fetchBooks();
    } catch (error) {
        console.error('Delete error:', error);
        alert('Failed to delete book');
    }
}

// Export CSV - Export selected or all
async function exportCSV() {
    let url = `${API_BASE}/export`;
    
    // If there are selected items, export only those
    if (selectedIds.size > 0) {
        const idsArray = Array.from(selectedIds);
        url += `?ids=${idsArray.join(',')}`;
        console.log(`Exporting ${selectedIds.size} selected books`);
    } else {
        // Ask user if they want to export all
        if (!confirm('No books selected. Do you want to export ALL books?')) {
            return;
        }
        console.log('Exporting all books');
    }
    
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
        fetchBooks();
    } catch (error) {
        console.error('Import error:', error);
        alert('Failed to import CSV: ' + error.message);
    }
}

function initBookManagement() {
    console.log('Initializing book management with Go backend...');
    
    const searchEl = document.getElementById('search');
    const perPageEl = document.getElementById('perPage');
    
    if (!searchEl || !perPageEl) {
        console.log('Elements not ready, retrying...');
        setTimeout(initBookManagement, 200);
        return;
    }

    searchEl.addEventListener('input', (e) => {
        searchQuery = e.target.value;
        currentPage = 1;
        fetchBooks();
    });

    perPageEl.addEventListener('change', (e) => {
        perPage = parseInt(e.target.value);
        currentPage = 1;
        fetchBooks();
    });

    document.getElementById('btnRefresh')?.addEventListener('click', () => {
        searchEl.value = '';
        searchQuery = '';
        currentPage = 1;
        fetchBooks();
    });

    // Updated Select All logic - fetch all IDs from all pages
    document.getElementById('selectAll')?.addEventListener('change', async (e) => {
        if (e.target.checked) {
            // Fetch all IDs from server
            e.target.disabled = true;
            const allIds = await fetchAllBookIds();
            allIds.forEach(id => selectedIds.add(id));
            e.target.disabled = false;
        } else {
            selectedIds.clear();
        }
        updateSelectedCount();
    });

    document.getElementById('btnDeleteSelected')?.addEventListener('click', async () => {
        if (selectedIds.size === 0) return;
        if (!confirm(`Delete ${selectedIds.size} selected books?`)) return;
        
        try {
            await fetch(API_BASE, {
                method: 'DELETE',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ ids: Array.from(selectedIds) })
            });
            
            selectedIds.clear();
            fetchBooks();
        } catch (error) {
            console.error('Bulk delete error:', error);
            alert('Failed to delete books');
        }
    });

    document.getElementById('btnAdd')?.addEventListener('click', () => {
        window.location.href = 'create.html';
    });

    // Export CSV button
    document.getElementById('btnExportExcel')?.addEventListener('click', () => {
        exportCSV();
    });

    // Import CSV - create hidden input
    const importInput = document.createElement('input');
    importInput.type = 'file';
    importInput.accept = '.csv';
    importInput.style.display = 'none';
    importInput.id = 'csvImportInput';
    document.body.appendChild(importInput);

    importInput.addEventListener('change', (e) => {
        if (e.target.files.length > 0) {
            importCSV(e.target.files[0]);
            e.target.value = '';
        }
    });

    // Add import button if not exists
    const btnImport = document.getElementById('btnImportCSV');
    if (btnImport) {
        btnImport.addEventListener('click', () => {
            importInput.click();
        });
    }

    // Sort columns
    document.querySelectorAll('th[data-sort]').forEach(th => {
        th.style.cursor = 'pointer';
        th.addEventListener('click', () => {
            const field = th.dataset.sort;
            if (sortField === field) {
                sortDir = sortDir === 'asc' ? 'desc' : 'asc';
            } else {
                sortField = field;
                sortDir = 'asc';
            }
            fetchBooks();
        });
    });

    // Initial load
    fetchBooks();
}

// Start initialization
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initBookManagement);
} else {
    initBookManagement();
}