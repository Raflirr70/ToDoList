/**
 * ZENITH TODOLIST - CLIENT APPLICATION LOGIC
 * Clean Architecture • Go Gin • PostgreSQL
 */

document.addEventListener('DOMContentLoaded', () => {
    // App State
    const state = {
        todos: [],
        currentUser: null,
        currentFilter: 'all', // 'all' | 'pending' | 'completed'
        searchQuery: '',
        deletingId: null,
    };

    // DOM Elements
    const elements = {
        taskGrid: document.getElementById('taskGrid'),
        loadingState: document.getElementById('loadingState'),
        emptyState: document.getElementById('emptyState'),
        statTotal: document.getElementById('statTotal'),
        statPending: document.getElementById('statPending'),
        statCompleted: document.getElementById('statCompleted'),
        progressPercentage: document.getElementById('progressPercentage'),
        progressBarFill: document.getElementById('progressBarFill'),
        listCountBadge: document.getElementById('listCountBadge'),
        listCategoryTitle: document.getElementById('listCategoryTitle'),
        searchInput: document.getElementById('searchInput'),
        clearSearchBtn: document.getElementById('clearSearchBtn'),
        filterBtns: document.querySelectorAll('.filter-btn'),
        userName: document.getElementById('userName'),
        userAvatar: document.getElementById('userAvatar'),
        
        // Modals
        openAddModalBtn: document.getElementById('openAddModalBtn'),
        emptyAddBtn: document.getElementById('emptyAddBtn'),
        addModalBackdrop: document.getElementById('addModalBackdrop'),
        closeAddModalBtn: document.getElementById('closeAddModalBtn'),
        cancelAddModalBtn: document.getElementById('cancelAddModalBtn'),
        addTodoForm: document.getElementById('addTodoForm'),
        addListName: document.getElementById('addListName'),
        addDescription: document.getElementById('addDescription'),
        
        editModalBackdrop: document.getElementById('editModalBackdrop'),
        closeEditModalBtn: document.getElementById('closeEditModalBtn'),
        cancelEditModalBtn: document.getElementById('cancelEditModalBtn'),
        editTodoForm: document.getElementById('editTodoForm'),
        editListID: document.getElementById('editListID'),
        editListName: document.getElementById('editListName'),
        editDescription: document.getElementById('editDescription'),
        editStatus: document.getElementById('editStatus'),
        
        deleteModalBackdrop: document.getElementById('deleteModalBackdrop'),
        cancelDeleteBtn: document.getElementById('cancelDeleteBtn'),
        confirmDeleteBtn: document.getElementById('confirmDeleteBtn'),
        toastContainer: document.getElementById('toastContainer')
    };

    // Initialize App
    init();

    async function init() {
        renderIcons();
        attachEventListeners();
        await loadCurrentUser();
        await loadTodos();
    }

    function renderIcons() {
        if (window.lucide) {
            window.lucide.createIcons();
        }
    }

    // Event Listeners
    function attachEventListeners() {
        // Filter Buttons
        elements.filterBtns.forEach(btn => {
            btn.addEventListener('click', () => {
                elements.filterBtns.forEach(b => b.classList.remove('active'));
                btn.classList.add('active');
                state.currentFilter = btn.dataset.filter;
                updateCategoryTitle();
                renderTodos();
            });
        });

        // Search Input
        elements.searchInput.addEventListener('input', (e) => {
            state.searchQuery = e.target.value.trim().toLowerCase();
            elements.clearSearchBtn.style.display = state.searchQuery ? 'flex' : 'none';
            renderTodos();
        });

        elements.clearSearchBtn.addEventListener('click', () => {
            elements.searchInput.value = '';
            state.searchQuery = '';
            elements.clearSearchBtn.style.display = 'none';
            renderTodos();
        });

        // Add Modal Open/Close
        elements.openAddModalBtn.addEventListener('click', () => openModal(elements.addModalBackdrop));
        elements.emptyAddBtn.addEventListener('click', () => openModal(elements.addModalBackdrop));
        elements.closeAddModalBtn.addEventListener('click', () => closeModal(elements.addModalBackdrop));
        elements.cancelAddModalBtn.addEventListener('click', () => closeModal(elements.addModalBackdrop));

        // Add Form Submit
        elements.addTodoForm.addEventListener('submit', handleAddTodo);

        // Edit Modal Close
        elements.closeEditModalBtn.addEventListener('click', () => closeModal(elements.editModalBackdrop));
        elements.cancelEditModalBtn.addEventListener('click', () => closeModal(elements.editModalBackdrop));
        elements.editTodoForm.addEventListener('submit', handleEditTodo);

        // Delete Modal Close & Confirm
        elements.cancelDeleteBtn.addEventListener('click', () => closeModal(elements.deleteModalBackdrop));
        elements.confirmDeleteBtn.addEventListener('click', handleConfirmDelete);

        // Close modal on backdrop click
        [elements.addModalBackdrop, elements.editModalBackdrop, elements.deleteModalBackdrop].forEach(backdrop => {
            backdrop.addEventListener('click', (e) => {
                if (e.target === backdrop) closeModal(backdrop);
            });
        });

        // Close on Escape key
        document.addEventListener('keydown', (e) => {
            if (e.key === 'Escape') {
                closeModal(elements.addModalBackdrop);
                closeModal(elements.editModalBackdrop);
                closeModal(elements.deleteModalBackdrop);
            }
        });
    }

    function openModal(modal) {
        modal.classList.add('show');
        const firstInput = modal.querySelector('input[type="text"]');
        if (firstInput) {
            setTimeout(() => firstInput.focus(), 100);
        }
    }

    function closeModal(modal) {
        modal.classList.remove('show');
    }

    function updateCategoryTitle() {
        const titles = {
            all: 'Daftar Semua Tugas',
            pending: 'Daftar Tugas Belum Selesai',
            completed: 'Daftar Tugas Terselesaikan'
        };
        elements.listCategoryTitle.textContent = titles[state.currentFilter] || 'Daftar Tugas';
    }

    // ==========================================
    // API CALLS & DATA HANDLING
    // ==========================================

    async function loadCurrentUser() {
        try {
            const res = await fetch('/api/v1/users/default');
            const data = await res.json();
            if (data.success && data.data) {
                state.currentUser = data.data;
                elements.userName.textContent = state.currentUser.name;
                elements.userAvatar.textContent = state.currentUser.name.charAt(0).toUpperCase();
            }
        } catch (err) {
            console.warn('Gagal memuat default user:', err);
            elements.userName.textContent = 'Pengguna';
        }
    }

    async function loadTodos() {
        elements.loadingState.style.display = 'flex';
        elements.emptyState.style.display = 'none';
        elements.taskGrid.innerHTML = '';

        try {
            const res = await fetch('/api/v1/todos');
            const data = await res.json();
            if (data.success) {
                state.todos = data.data || [];
                updateStats();
                renderTodos();
            } else {
                showToast(data.message || 'Gagal memuat tugas', 'error');
            }
        } catch (err) {
            console.error('Error load todos:', err);
            showToast('Gagal terhubung ke server API', 'error');
        } finally {
            elements.loadingState.style.display = 'none';
        }
    }

    async function handleAddTodo(e) {
        e.preventDefault();
        const listname = elements.addListName.value.trim();
        const description = elements.addDescription.value.trim();

        if (!listname) {
            showToast('Judul tugas wajib diisi', 'error');
            return;
        }

        const payload = {
            listname: listname,
            description: description,
            userid: state.currentUser ? state.currentUser.userid : 1
        };

        try {
            const res = await fetch('/api/v1/todos', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });
            const data = await res.json();

            if (data.success) {
                state.todos.unshift(data.data);
                updateStats();
                renderTodos();
                closeModal(elements.addModalBackdrop);
                elements.addTodoForm.reset();
                showToast('Tugas baru berhasil disimpan ke PostgreSQL!', 'success');
            } else {
                showToast(data.message || 'Gagal menambahkan tugas', 'error');
            }
        } catch (err) {
            console.error('Error add todo:', err);
            showToast('Gagal menghubungi server', 'error');
        }
    }

    async function toggleTodoStatus(listID) {
        try {
            const res = await fetch(`/api/v1/todos/${listID}/toggle`, {
                method: 'PATCH'
            });
            const data = await res.json();

            if (data.success) {
                const updated = data.data;
                const index = state.todos.findIndex(t => t.listid === listID);
                if (index !== -1) {
                    state.todos[index] = updated;
                    updateStats();
                    renderTodos();
                    showToast(`Status tugas diubah: ${updated.status === 'completed' ? 'Selesai' : 'Belum Selesai'}`, 'info');
                }
            } else {
                showToast(data.message || 'Gagal mengubah status', 'error');
            }
        } catch (err) {
            console.error('Error toggle status:', err);
            showToast('Gagal mengubah status', 'error');
        }
    }

    function openEditModal(todo) {
        elements.editListID.value = todo.listid;
        elements.editListName.value = todo.listname;
        elements.editDescription.value = todo.description || '';
        elements.editStatus.value = todo.status || 'pending';
        openModal(elements.editModalBackdrop);
    }

    async function handleEditTodo(e) {
        e.preventDefault();
        const listID = parseInt(elements.editListID.value, 10);
        const listname = elements.editListName.value.trim();
        const description = elements.editDescription.value.trim();
        const status = elements.editStatus.value;

        if (!listname) {
            showToast('Judul tugas wajib diisi', 'error');
            return;
        }

        const payload = {
            listname: listname,
            description: description,
            status: status
        };

        try {
            const res = await fetch(`/api/v1/todos/${listID}`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });
            const data = await res.json();

            if (data.success) {
                const updated = data.data;
                const index = state.todos.findIndex(t => t.listid === listID);
                if (index !== -1) {
                    state.todos[index] = updated;
                    updateStats();
                    renderTodos();
                    closeModal(elements.editModalBackdrop);
                    showToast('Perubahan tugas berhasil disimpan!', 'success');
                }
            } else {
                showToast(data.message || 'Gagal memperbarui tugas', 'error');
            }
        } catch (err) {
            console.error('Error edit todo:', err);
            showToast('Gagal menyimpan perubahan', 'error');
        }
    }

    function openDeleteModal(listID) {
        state.deletingId = listID;
        openModal(elements.deleteModalBackdrop);
    }

    async function handleConfirmDelete() {
        if (!state.deletingId) return;

        try {
            const res = await fetch(`/api/v1/todos/${state.deletingId}`, {
                method: 'DELETE'
            });
            const data = await res.json();

            if (data.success) {
                state.todos = state.todos.filter(t => t.listid !== state.deletingId);
                updateStats();
                renderTodos();
                closeModal(elements.deleteModalBackdrop);
                showToast('Tugas berhasil dihapus dari database', 'success');
            } else {
                showToast(data.message || 'Gagal menghapus tugas', 'error');
            }
        } catch (err) {
            console.error('Error delete todo:', err);
            showToast('Gagal menghapus tugas', 'error');
        } finally {
            state.deletingId = null;
        }
    }

    // ==========================================
    // RENDER & UI UPDATES
    // ==========================================

    function updateStats() {
        const total = state.todos.length;
        const completed = state.todos.filter(t => t.status === 'completed').length;
        const pending = total - completed;
        const percentage = total > 0 ? Math.round((completed / total) * 100) : 0;

        elements.statTotal.textContent = total;
        elements.statPending.textContent = pending;
        elements.statCompleted.textContent = completed;
        elements.progressPercentage.textContent = `${percentage}%`;
        elements.progressBarFill.style.width = `${percentage}%`;
    }

    function renderTodos() {
        // Filter by Status
        let filtered = state.todos.filter(todo => {
            if (state.currentFilter === 'pending') return todo.status !== 'completed';
            if (state.currentFilter === 'completed') return todo.status === 'completed';
            return true;
        });

        // Filter by Search Query
        if (state.searchQuery) {
            filtered = filtered.filter(todo => {
                const nameMatch = todo.listname.toLowerCase().includes(state.searchQuery);
                const descMatch = (todo.description || '').toLowerCase().includes(state.searchQuery);
                return nameMatch || descMatch;
            });
        }

        elements.listCountBadge.textContent = `${filtered.length} tugas`;

        if (filtered.length === 0) {
            elements.taskGrid.innerHTML = '';
            elements.emptyState.style.display = 'flex';
            renderIcons();
            return;
        }

        elements.emptyState.style.display = 'none';
        elements.taskGrid.innerHTML = filtered.map(todo => createTodoCardHTML(todo)).join('');

        // Attach action handlers to dynamic cards
        filtered.forEach(todo => {
            const card = document.getElementById(`todo-${todo.listid}`);
            if (!card) return;

            const checkBtn = card.querySelector('.btn-check');
            const editBtn = card.querySelector('.btn-edit');
            const deleteBtn = card.querySelector('.btn-delete');

            checkBtn.addEventListener('click', () => toggleTodoStatus(todo.listid));
            editBtn.addEventListener('click', () => openEditModal(todo));
            deleteBtn.addEventListener('click', () => openDeleteModal(todo.listid));
        });

        renderIcons();
    }

    function createTodoCardHTML(todo) {
        const isCompleted = todo.status === 'completed';
        const formattedDate = formatDateTime(todo.created_at);

        return `
            <article class="task-card ${isCompleted ? 'completed' : ''}" id="todo-${todo.listid}">
                <div class="task-checkbox-wrapper">
                    <button class="custom-checkbox btn-check" title="${isCompleted ? 'Tandai belum selesai' : 'Tandai selesai'}">
                        <i data-lucide="check"></i>
                    </button>
                </div>
                
                <div class="task-content">
                    <h4 class="task-title">${escapeHTML(todo.listname)}</h4>
                    ${todo.description ? `<p class="task-desc">${escapeHTML(todo.description)}</p>` : ''}
                    
                    <div class="task-meta">
                        <span class="status-badge ${isCompleted ? 'badge-completed' : 'badge-pending'}">
                            ${isCompleted ? 'Selesai' : 'Pending'}
                        </span>
                        <div class="meta-item">
                            <i data-lucide="calendar"></i>
                            <span>${formattedDate}</span>
                        </div>
                    </div>
                </div>

                <div class="task-actions">
                    <button class="icon-btn btn-edit" title="Edit Tugas">
                        <i data-lucide="edit-2"></i>
                    </button>
                    <button class="icon-btn btn-delete" title="Hapus Tugas">
                        <i data-lucide="trash-2"></i>
                    </button>
                </div>
            </article>
        `;
    }

    function formatDateTime(isoString) {
        if (!isoString) return '-';
        try {
            const d = new Date(isoString);
            return d.toLocaleDateString('id-ID', {
                day: 'numeric',
                month: 'short',
                year: 'numeric',
                hour: '2-digit',
                minute: '2-digit'
            });
        } catch {
            return isoString;
        }
    }

    function escapeHTML(str) {
        if (!str) return '';
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }

    // ==========================================
    // TOAST NOTIFICATIONS
    // ==========================================

    function showToast(message, type = 'info') {
        const toast = document.createElement('div');
        toast.className = `toast toast-${type}`;
        
        const icons = {
            success: 'check-circle',
            error: 'alert-circle',
            info: 'info'
        };

        toast.innerHTML = `
            <div class="toast-icon">
                <i data-lucide="${icons[type] || 'info'}"></i>
            </div>
            <div class="toast-message">${escapeHTML(message)}</div>
        `;

        elements.toastContainer.appendChild(toast);
        renderIcons();

        setTimeout(() => {
            toast.style.animation = 'toastSlideOut 0.4s cubic-bezier(0.16, 1, 0.3, 1) forwards';
            setTimeout(() => toast.remove(), 400);
        }, 3200);
    }
});
