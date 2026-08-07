// Indic Literature Assistant — Interactive frontend UI logic
(() => {
    // Application State
    let authors = [];
    let selectedAuthor = null;
    let chatHistory = [];
    let isSending = false;
    let isDiscovering = false;

    // DOM Element References
    const brandHome = document.getElementById('brand-home');
    const btnPortalHome = document.getElementById('btn-portal-home');
    const authorToggleBtn = document.getElementById('author-toggle-btn');
    const authorCurrentName = document.getElementById('author-current-name');
    const authorMenu = document.getElementById('author-menu');
    const authorSearchInput = document.getElementById('author-search-input');
    const menuPortalItem = document.getElementById('menu-portal-item');
    const authorsList = document.getElementById('authors-list');
    const discoverActionWrap = document.getElementById('discover-action-wrap');
    const discoverBtn = document.getElementById('discover-btn');
    const discoverTargetName = document.getElementById('discover-target-name');
    const btnOpenAdd = document.getElementById('btn-open-add');

    const discoveryBanner = document.getElementById('discovery-banner');
    const discoveryBannerText = document.getElementById('discovery-banner-text');

    const chatArea = document.getElementById('chat-area');
    const chatMessages = document.getElementById('chat-messages');
    const messageInput = document.getElementById('message-input');
    const sendBtn = document.getElementById('send-btn');

    const addModal = document.getElementById('add-modal');
    const modalCloseBtn = document.getElementById('modal-close-btn');
    const modalCancelBtn = document.getElementById('modal-cancel-btn');
    const modalForm = document.getElementById('modal-form');
    const modalAuthorInput = document.getElementById('modal-author-input');
    const categoryResults = document.getElementById('category-results');
    const resultsTitle = document.getElementById('results-title');
    const resultsGrid = document.getElementById('results-grid');

    // Featured Literary Traditions & Collections
    const TRADITIONS = [
        {
            name: "Sanskrit Classics",
            icon: "📘",
            category: "Category:Sanskrit-language books",
            authors: ["Vedavyasa", "Amarakosha", "Singabhupala"]
        },
        {
            name: "Bengali Renaissance",
            icon: "📕",
            category: "Category:Bengali scanned books by writer",
            authors: ["Rabindranath Tagore", "Bankim Chandra Chattopadhyay", "Sukumar Ray"]
        },
        {
            name: "Marathi Sahitya",
            icon: "📙",
            category: "Category:Marathi-language_books",
            authors: ["Sant Tukaram", "Pandurang Sadashiv Sane", "Pralhad Keshav Atre"]
        },
        {
            name: "Hindi & Urdu Classics",
            icon: "📗",
            category: "Category:Hindi-language books",
            authors: ["Premchand", "Mirza Ghalib", "Devaki Nandan Khatri"]
        }
    ];

    // Application Initialization & Event Listener Setup
    async function init() {
        await loadAuthors();

        // Event Listeners
        if (brandHome) brandHome.addEventListener('click', showHeritagePortal);
        if (btnPortalHome) btnPortalHome.addEventListener('click', showHeritagePortal);
        if (menuPortalItem) {
            menuPortalItem.addEventListener('click', () => {
                showHeritagePortal();
                closeAuthorMenu();
            });
        }

        authorToggleBtn.addEventListener('click', toggleAuthorMenu);
        authorSearchInput.addEventListener('input', onAuthorSearchInput);
        authorSearchInput.addEventListener('keydown', onAuthorSearchKeydown);
        discoverBtn.addEventListener('click', () => {
            const query = authorSearchInput.value.trim();
            if (query) discoverAuthorOrCategory(query);
        });

        btnOpenAdd.addEventListener('click', openModal);
        modalCloseBtn.addEventListener('click', closeModal);
        modalCancelBtn.addEventListener('click', closeModal);
        modalForm.addEventListener('submit', onModalSubmit);
        addModal.addEventListener('click', (e) => {
            if (e.target === addModal) closeModal();
        });

        // Curated Collection Chips inside Modal
        document.querySelectorAll('.modal-card .chip-btn').forEach(btn => {
            btn.addEventListener('click', () => {
                const cat = btn.dataset.category;
                modalAuthorInput.value = cat;
                discoverAuthorOrCategory(cat);
            });
        });

        document.addEventListener('keydown', (e) => {
            if (e.key === 'Escape') {
                closeModal();
                closeAuthorMenu();
            }
        });

        sendBtn.addEventListener('click', sendMessage);
        messageInput.addEventListener('keydown', onInputKeydown);
        messageInput.addEventListener('input', autoResizeInput);

        // Close dropdown when clicking outside
        document.addEventListener('click', (e) => {
            if (!authorToggleBtn.contains(e.target) && !authorMenu.contains(e.target)) {
                closeAuthorMenu();
            }
        });

        // Initial landing state: Always show the rich Heritage Portal
        showHeritagePortal();
    }

    // Fetch cataloged authors from the server
    async function loadAuthors() {
        try {
            const res = await fetch('/api/authors');
            if (!res.ok) throw new Error('Failed to load authors');
            const data = await res.json();
            authors = data.authors || [];
            renderAuthorsList(authors);
        } catch (err) {
            console.error('Error loading authors:', err);
            authorsList.innerHTML = '<div style="padding:8px;color:var(--text-muted);font-size:12px;">Failed to load authors</div>';
        }
    }

    function renderAuthorsList(list) {
        authorsList.innerHTML = '';
        if (list.length === 0) {
            authorsList.innerHTML = '<div style="padding:10px 8px;color:var(--text-muted);font-size:12px;text-align:center;">No matching author found</div>';
            return;
        }

        list.forEach(a => {
            const btn = document.createElement('button');
            btn.className = 'author-item-btn';
            if (selectedAuthor && selectedAuthor.name.toLowerCase() === a.name.toLowerCase()) {
                btn.classList.add('selected');
            }
            btn.innerHTML = `
                <span>${escapeHtml(a.name)}</span>
                <span class="author-item-works-count">${a.books?.length || 0} works</span>
            `;
            btn.addEventListener('click', () => {
                selectAuthor(a);
                closeAuthorMenu();
            });
            authorsList.appendChild(btn);
        });
    }

    // Author Dropdown Menu Management
    function toggleAuthorMenu() {
        const isHidden = authorMenu.hidden;
        if (isHidden) {
            openAuthorMenu();
        } else {
            closeAuthorMenu();
        }
    }

    function openAuthorMenu() {
        authorMenu.hidden = false;
        authorToggleBtn.setAttribute('aria-expanded', 'true');
        authorSearchInput.value = '';
        renderAuthorsList(authors);
        discoverActionWrap.hidden = true;
        authorSearchInput.focus();
    }

    function closeAuthorMenu() {
        authorMenu.hidden = true;
        authorToggleBtn.setAttribute('aria-expanded', 'false');
    }

    function onAuthorSearchInput() {
        const query = authorSearchInput.value.trim().toLowerCase();
        if (!query) {
            renderAuthorsList(authors);
            discoverActionWrap.hidden = true;
            return;
        }

        const filtered = authors.filter(a => a.name.toLowerCase().includes(query));
        renderAuthorsList(filtered);

        const exact = authors.find(a => a.name.toLowerCase() === query);
        if (!exact) {
            discoverTargetName.textContent = `"${authorSearchInput.value.trim()}"`;
            discoverActionWrap.hidden = false;
        } else {
            discoverActionWrap.hidden = true;
        }
    }

    function onAuthorSearchKeydown(e) {
        if (e.key === 'Enter') {
            e.preventDefault();
            const query = authorSearchInput.value.trim();
            if (!query) return;

            const exact = authors.find(a => a.name.toLowerCase() === query.toLowerCase());
            if (exact) {
                selectAuthor(exact);
                closeAuthorMenu();
            } else {
                discoverAuthorOrCategory(query);
            }
        }
    }

    // Author Selection Handler
    function selectAuthor(author) {
        selectedAuthor = author;
        authorCurrentName.textContent = author.name;
        messageInput.disabled = false;
        sendBtn.disabled = false;
        messageInput.placeholder = `Ask about ${author.name}'s philosophy, literary style, or works…`;
        chatHistory = [];
        chatMessages.innerHTML = '';
        renderAuthorsList(authors);

        showAuthorWorkspace(author);
        messageInput.focus();
    }

    // Heritage Portal View (Default Landing Page)
    function showHeritagePortal() {
        selectedAuthor = null;
        authorCurrentName.textContent = "Select Author";
        messageInput.disabled = true;
        sendBtn.disabled = true;
        messageInput.placeholder = "Select an author above or choose from the heritage portal to begin…";
        chatHistory = [];
        chatMessages.innerHTML = '';
        renderAuthorsList(authors);

        const portal = document.createElement('div');
        portal.className = 'heritage-portal';

        portal.innerHTML = `
            <!-- Hero Card -->
            <div class="portal-hero">
                <div class="portal-emblem">
                    <span>🏛️</span>
                    <span>Wikimedia Commons & Wikisource Open Archives</span>
                </div>
                <h2 class="portal-title">Indic Literature Heritage Assistant</h2>
                <p class="portal-subtitle">
                    Engage in strictly-scoped conversational dialogues on centuries of digitized Indic philosophy, poetry, and literature grounded on public-domain archives.
                </p>
                <div class="portal-stats-strip">
                    <div class="stat-pill">
                        <span class="stat-icon">📚</span>
                        <span><strong>${authors.length}+</strong> Authors Cataloged</span>
                    </div>
                    <span class="stat-sep">·</span>
                    <div class="stat-pill">
                        <span class="stat-icon">📜</span>
                        <span><strong>${authors.reduce((acc, a) => acc + (a.books?.length || 0), 0)}+</strong> Digitized Texts</span>
                    </div>
                    <span class="stat-sep">·</span>
                    <div class="stat-pill">
                        <span class="stat-icon">🔗</span>
                        <span>Direct Commons Grounding</span>
                    </div>
                </div>
            </div>

            <!-- Traditions & Featured Authors Grid -->
            <div class="traditions-section">
                <div class="section-header">
                    <h3 class="section-title">Explore Literary Traditions</h3>
                    <span class="section-hint">Click any writer to start dialogue</span>
                </div>
                <div class="traditions-grid">
                    ${TRADITIONS.map(t => `
                        <div class="tradition-card">
                            <div class="tradition-top">
                                <span class="tradition-icon">${t.icon}</span>
                                <span class="tradition-name">${t.name}</span>
                            </div>
                            <div class="tradition-authors">
                                ${t.authors.map(name => {
                                    const found = authors.find(a => a.name.toLowerCase().includes(name.toLowerCase()));
                                    const count = found?.books?.length || 'Digital';
                                    return `
                                        <button type="button" class="tradition-author-chip" data-name="${escapeHtml(name)}">
                                            <span>${escapeHtml(name)}</span>
                                            <span style="font-size:10px;color:var(--text-muted);">${count} works</span>
                                        </button>
                                    `;
                                }).join('')}
                            </div>
                            <button type="button" class="tradition-browse-btn" data-category="${escapeHtml(t.category)}">
                                <span>Browse Collection →</span>
                            </button>
                        </div>
                    `).join('')}
                </div>
            </div>

            <!-- Collection Quick Bar -->
            <div class="portal-collections-bar">
                <span class="collections-bar-title">Curated Wikimedia Collections:</span>
                <div class="collections-bar-chips">
                    <button type="button" class="chip-btn" data-category="Category:Marathi-language_books">
                        <span>📙 Marathi Sahitya</span>
                    </button>
                    <button type="button" class="chip-btn" data-category="Category:Bengali scanned books by writer">
                        <span>📕 Bengali Writers</span>
                    </button>
                    <button type="button" class="chip-btn" data-category="Category:Hindi-language books">
                        <span>📗 Hindi Literature</span>
                    </button>
                    <button type="button" class="chip-btn" data-category="Category:Sanskrit-language books">
                        <span>📘 Sanskrit Classics</span>
                    </button>
                </div>
            </div>

            <!-- How It Works Strip -->
            <div class="how-it-works-grid">
                <div class="how-card">
                    <div class="how-num">1</div>
                    <div class="how-body">
                        <h4>Open Wikimedia Digits</h4>
                        <p>Searches and catalogs digitized Indic manuscripts directly from Wikimedia Commons & Wikisource.</p>
                    </div>
                </div>
                <div class="how-card">
                    <div class="how-num">2</div>
                    <div class="how-body">
                        <h4>Scoped AI Dialogues</h4>
                        <p>Discusses literary style, themes, and life strictly scoped to the active writer using Gemini.</p>
                    </div>
                </div>
                <div class="how-card">
                    <div class="how-num">3</div>
                    <div class="how-body">
                        <h4>Direct Commons Reading</h4>
                        <p>When asked to read full books, seamlessly directs you to authentic public-domain scans on Wikimedia.</p>
                    </div>
                </div>
            </div>
        `;

        chatMessages.appendChild(portal);

        // Bind author chips on heritage portal
        portal.querySelectorAll('.tradition-author-chip').forEach(btn => {
            btn.addEventListener('click', async () => {
                const name = btn.dataset.name;
                const found = authors.find(a => a.name.toLowerCase().includes(name.toLowerCase()));
                if (found) {
                    selectAuthor(found);
                } else {
                    await discoverAuthorOrCategory(name);
                }
            });
        });

        // Bind collection browse buttons
        portal.querySelectorAll('.tradition-browse-btn, .chip-btn').forEach(btn => {
            btn.addEventListener('click', () => {
                const cat = btn.dataset.category;
                discoverAuthorOrCategory(cat);
            });
        });
    }

    // Active Author Workspace View
    function showAuthorWorkspace(author) {
        const books = author.books || [];
        const initials = getInitials(author.name);
        const wikiCategoryUrl = `https://commons.wikimedia.org/wiki/Special:Search?search=${encodeURIComponent(author.name)}`;

        const workspace = document.createElement('div');
        workspace.className = 'author-workspace';

        const suggestions = getSuggestions(author);

        workspace.innerHTML = `
            <!-- Author Header Card -->
            <div class="author-header-card">
                <div class="author-top-row">
                    <div class="author-profile-left">
                        <div class="author-avatar-seal">${escapeHtml(initials)}</div>
                        <div class="author-name-wrap">
                            <h2 class="author-workspace-title">${escapeHtml(author.name)}</h2>
                            <div class="author-meta-badges">
                                <a href="${wikiCategoryUrl}" target="_blank" rel="noopener" class="badge-wiki-verified" title="Open search on Wikimedia Commons">
                                    <span>🏛️ Verified on Wikimedia</span>
                                    <span style="font-size:10px;">↗</span>
                                </a>
                                <span class="badge-works-count">${books.length} digitized works cataloged</span>
                            </div>
                        </div>
                    </div>
                </div>

                <p class="author-scope-desc">
                    Assistant is strictly scoped to the literary works, philosophical traditions, and historical context of <strong>${escapeHtml(author.name)}</strong>.
                </p>

                ${books.length > 0 ? `
                    <div class="bookshelf-section">
                        <span class="bookshelf-title">Digitized Manuscripts & Works (Wikimedia Commons):</span>
                        <div class="bookshelf-scroll">
                            ${books.map(b => `
                                <a href="${escapeHtml(b.commons_url)}" target="_blank" rel="noopener" class="book-card-mini" title="Open scanned manuscript on Wikimedia Commons">
                                    <span class="book-mini-icon">📖</span>
                                    <span>${escapeHtml(b.title)}</span>
                                    <span class="book-mini-ext">↗</span>
                                </a>
                            `).join('')}
                        </div>
                    </div>
                ` : ''}
            </div>

            <!-- Curated Thought Starters -->
            <div class="starters-section">
                <div class="starters-grid">
                    ${suggestions.map(s => `
                        <button type="button" class="starter-card" data-prompt="${escapeHtml(s.prompt)}">
                            <span>${escapeHtml(s.label)}</span>
                            <span class="starter-arrow">→</span>
                        </button>
                    `).join('')}
                </div>
            </div>
        `;

        chatMessages.appendChild(workspace);

        workspace.querySelectorAll('.starter-card').forEach(card => {
            card.addEventListener('click', () => {
                messageInput.value = card.dataset.prompt;
                autoResizeInput();
                sendMessage();
            });
        });
    }

    function getInitials(name) {
        if (!name) return "✦";
        const parts = name.trim().split(/\s+/);
        if (parts.length === 1) return parts[0].substring(0, 2).toUpperCase();
        return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
    }

    function getSuggestions(author) {
        const name = author.name;
        const firstBook = author.books[0]?.title || 'their famous writings';
        return [
            {
                label: `💡 Central themes & philosophy in ${firstBook}`,
                prompt: `What are the central literary and philosophical themes in ${firstBook}?`
            },
            {
                label: `🏛️ ${name}'s literary style & historical context`,
                prompt: `Tell me about ${name}'s literary style, influences, and historical background.`
            },
            {
                label: `📜 Where can I read the full text of ${firstBook}?`,
                prompt: `Can I read the original manuscript of ${firstBook}?`
            },
        ];
    }

    // Discovery Modal Dialog Management
    function openModal() {
        closeAuthorMenu();
        addModal.hidden = false;
        categoryResults.hidden = true;
        resultsGrid.innerHTML = '';
        modalAuthorInput.value = '';
        setTimeout(() => modalAuthorInput.focus(), 50);
    }

    function closeModal() {
        addModal.hidden = true;
    }

    async function onModalSubmit(e) {
        e.preventDefault();
        const input = modalAuthorInput.value.trim();
        if (!input) return;
        await discoverAuthorOrCategory(input);
    }

    // Dynamic Discovery Engine (Searches Wikimedia for Authors & Collections)
    async function discoverAuthorOrCategory(query) {
        if (isDiscovering || !query) return;
        isDiscovering = true;
        closeAuthorMenu();

        // Show loading indicator on search button
        const submitBtn = document.getElementById('modal-submit-btn');
        const originalSubmitText = submitBtn ? submitBtn.innerHTML : '';
        if (submitBtn) {
            submitBtn.disabled = true;
            submitBtn.innerHTML = '<span>Searching Wikimedia…</span>';
        }
        document.querySelectorAll('.chip-btn').forEach(btn => btn.disabled = true);

        showDiscoveryBanner(`Querying Wikimedia Commons & Wikisource archives for "${query}"...`);

        try {
            const res = await fetch('/api/authors/discover', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ name: query }),
            });

            const data = await res.json();

            if (!res.ok) {
                showDiscoveryBanner(data.error || `Could not find literary works for "${query}".`, 4500);
                return;
            }

            // If a category was browsed (multiple authors found)
            if (data.is_category && data.authors && data.authors.length > 0) {
                showDiscoveryBanner(`✓ Cataloged ${data.authors.length} writers from collection!`, 3500);
                await loadAuthors();

                // Render results in modal
                resultsTitle.textContent = `Discovered ${data.authors.length} Writers:`;
                resultsGrid.innerHTML = '';
                data.authors.forEach(auth => {
                    const card = document.createElement('div');
                    card.className = 'result-author-card';
                    card.innerHTML = `
                        <strong>${escapeHtml(auth.name)}</strong>
                        <span class="result-works-count">${auth.books?.length || 0} works →</span>
                    `;
                    card.addEventListener('click', () => {
                        const matched = authors.find(a => a.name.toLowerCase() === auth.name.toLowerCase()) || auth;
                        selectAuthor(matched);
                        closeModal();
                    });
                    resultsGrid.appendChild(card);
                });
                categoryResults.hidden = false;

                // Also auto-select the first discovered author
                const first = authors.find(a => a.name.toLowerCase() === data.authors[0].name.toLowerCase()) || data.authors[0];
                selectAuthor(first);
                return;
            }

            // Single Author discovered
            const discovered = data.author;
            closeModal();
            showDiscoveryBanner(`✓ Discovered & cataloged "${discovered.name}" (${discovered.books?.length || 0} works)`, 3500);

            // Refresh authors list & select author
            await loadAuthors();
            const matched = authors.find(a => a.name.toLowerCase() === discovered.name.toLowerCase()) || discovered;
            selectAuthor(matched);

        } catch (err) {
            console.error('Discovery error:', err);
            showDiscoveryBanner('Network error during Wikimedia discovery. Please try again.', 4000);
        } finally {
            isDiscovering = false;
            if (submitBtn) {
                submitBtn.disabled = false;
                submitBtn.innerHTML = originalSubmitText;
            }
            document.querySelectorAll('.chip-btn').forEach(btn => btn.disabled = false);
        }
    }

    function showDiscoveryBanner(message, autoDismissMs = 0) {
        discoveryBannerText.textContent = message;
        discoveryBanner.hidden = false;

        if (autoDismissMs > 0) {
            setTimeout(() => {
                discoveryBanner.hidden = true;
            }, autoDismissMs);
        }
    }

    // Chat Message Dispatcher & Response Handler
    async function sendMessage() {
        const text = messageInput.value.trim();
        if (!text || !selectedAuthor || isSending) return;

        messageInput.value = '';
        autoResizeInput();

        // Clear out initial home portal or author header workspace on first user question
        const ws = chatMessages.querySelector('.author-workspace, .heritage-portal');
        if (ws) ws.remove();

        appendMessage('user', text);
        chatHistory.push({ role: 'user', content: text });

        isSending = true;
        messageInput.disabled = true;
        sendBtn.disabled = true;

        const typingEl = showTypingIndicator();

        try {
            const res = await fetch('/api/chat', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    author: selectedAuthor.name,
                    message: text,
                    history: chatHistory.slice(0, -1),
                }),
            });

            typingEl.remove();

            if (!res.ok) {
                const errData = await res.json().catch(() => ({}));
                appendMessage('assistant', errData.error || 'I encountered an error processing your request. Please try again.');
                return;
            }

            const data = await res.json();

            if (data.type === 'redirect' || (data.redirect && data.redirect_url)) {
                const redirectUrl = data.redirect_url || data.content;
                const bookTitle = data.book_title || 'this work';
                const msgText = data.reply || `📖 You can find **${bookTitle}** on Wikimedia Commons.`;
                appendRedirectCard(msgText, redirectUrl);
                chatHistory.push({
                    role: 'assistant',
                    content: `${msgText} [Read on Wikimedia Commons: ${redirectUrl}]`,
                });
            } else {
                const textResp = data.content || data.reply || '';
                appendMessage('assistant', textResp);
                chatHistory.push({ role: 'assistant', content: textResp });
            }
        } catch (err) {
            typingEl.remove();
            console.error('Chat error:', err);
            appendMessage('assistant', 'Network error. Please ensure the server is running and try again.');
        } finally {
            isSending = false;
            messageInput.disabled = false;
            sendBtn.disabled = false;
            messageInput.focus();
            scrollToBottom();
        }
    }

    // Message Renderers & Redirect Cards
    function appendMessage(role, text) {
        const msgDiv = document.createElement('div');
        msgDiv.className = `message message--${role}`;

        const meta = document.createElement('div');
        meta.className = 'message-meta';
        meta.textContent = role === 'user' ? 'You' : (selectedAuthor?.name ? `${selectedAuthor.name} Assistant` : 'Assistant');

        const bubble = document.createElement('div');
        bubble.className = 'message-bubble';
        bubble.innerHTML = formatMarkdown(text);

        msgDiv.appendChild(meta);
        msgDiv.appendChild(bubble);
        chatMessages.appendChild(msgDiv);
        scrollToBottom();
    }

    function appendRedirectCard(text, url) {
        const msgDiv = document.createElement('div');
        msgDiv.className = 'message message--redirect';

        const meta = document.createElement('div');
        meta.className = 'message-meta';
        meta.textContent = 'Wikimedia Commons Digital Archive';

        const bubble = document.createElement('div');
        bubble.className = 'message-bubble';
        bubble.innerHTML = formatMarkdown(text);

        const card = document.createElement('a');
        card.className = 'redirect-card';
        card.href = url;
        card.target = '_blank';
        card.rel = 'noopener noreferrer';

        let bookTitle = 'Digitized Work on Wikimedia Commons';
        try {
            const urlObj = new URL(url);
            const pathParts = urlObj.pathname.split('/');
            const rawTitle = decodeURIComponent(pathParts[pathParts.length - 1] || '');
            bookTitle = rawTitle.replace(/^File:/, '').replace(/\.(pdf|djvu)$/i, '').replace(/_/g, ' ') || bookTitle;
        } catch (_) {}

        card.innerHTML = `
            <div class="redirect-badge">📖</div>
            <div class="redirect-body">
                <span class="redirect-kicker">Wikimedia Commons · Public Domain Archive</span>
                <span class="redirect-title">${escapeHtml(bookTitle)}</span>
                <span class="redirect-link">${escapeHtml(url)} ↗</span>
            </div>
        `;

        msgDiv.appendChild(meta);
        msgDiv.appendChild(bubble);
        msgDiv.appendChild(card);
        chatMessages.appendChild(msgDiv);
        scrollToBottom();
    }

    function showTypingIndicator() {
        const typing = document.createElement('div');
        typing.className = 'typing-container';
        typing.innerHTML = '<div class="dot"></div><div class="dot"></div><div class="dot"></div>';
        chatMessages.appendChild(typing);
        scrollToBottom();
        return typing;
    }

    // Lightweight Markdown Formatter
    function formatMarkdown(text) {
        if (!text) return '';
        let html = escapeHtml(text);

        html = html.replace(/### (.*?)$/gm, '<h3>$1</h3>');
        html = html.replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>');
        html = html.replace(/\*(.*?)\*/g, '<em>$1</em>');
        html = html.replace(/^- (.*$)/gim, '<li>$1</li>');
        html = html.replace(/(<li>.*<\/li>)/gims, '<ul>$1</ul>');
        html = html.replace(/\n\n/g, '</p><p>');
        html = html.replace(/\n/g, '<br>');
        html = '<p>' + html + '</p>';
        html = html.replace(/<p><\/p>/g, '');
        html = html.replace(/\[(.+?)\]\((.+?)\)/g, '<a href="$2" target="_blank" rel="noopener" style="color:var(--accent-primary);text-decoration:underline;">$1</a>');

        return html;
    }

    function escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text || '';
        return div.innerHTML;
    }

    function scrollToBottom() {
        requestAnimationFrame(() => {
            chatArea.scrollTop = chatArea.scrollHeight;
        });
    }

    function autoResizeInput() {
        messageInput.style.height = 'auto';
        messageInput.style.height = Math.min(messageInput.scrollHeight, 120) + 'px';
    }

    function onInputKeydown(e) {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            sendMessage();
        }
    }

    // Start up the application once the DOM is loaded
    document.addEventListener('DOMContentLoaded', init);
})();
