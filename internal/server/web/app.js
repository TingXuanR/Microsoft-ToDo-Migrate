(() => {
  'use strict';

  const LANG_STORAGE_KEY = 'todo_migrate_lang';

  const I18N = {
    zh: {
      pageTitle: 'Microsoft To Do 导出工具',
      brandTag: '本地导出',
      viewGuideTitle: '查看图解指引',
      signOut: '退出',
      heroTitle: 'Microsoft To Do 导出工具',
      heroSubtitle: '一键备份全部待办清单与子任务，支持导出 JSON、CSV 与 ZIP。',
      stepsAria: '步骤',
      step1: '登录并点 Modify Permissions',
      step2: '在 Tasks.Read 点 Consent',
      step3: '切到 Access token 复制',
      openGraphExplorer: '打开 Graph Explorer ↗',
      clickToZoom: '点击查看大图',
      guideAlt: 'Graph Explorer 授权步骤图解（1 Modify Permissions，2 Consent Tasks.Read，3 复制 Access token）',
      tokenPlaceholder: '粘贴从 Graph Explorer 复制的 Access token...',
      tokenAria: 'Access token',
      connect: '连接账号',
      rememberToken: '记住登录',
      localOnlyNote: '仅使用 Tasks.Read 只读权限 · 数据全程在本地处理',
      listsTitle: '清单',
      selectAll: '全选',
      invertSelect: '反选',
      refresh: '刷新',
      loading: '加载中...',
      loadFailed: '加载失败：{msg}',
      noLists: '暂无清单',
      unnamed: '(未命名)',
      dedupNote: '已自动隐藏 {n} 个重复默认清单',
      selectedCount: '{n} / {total} 已选',
      filterListTip: '只看「{name}」',
      syncTasks: '拉取任务',
      cancel: '取消',
      statListsLabel: '清单',
      statTasksLabel: '任务',
      statActiveLabel: '未完成',
      statCompletedLabel: '已完成',
      includeCompleted: '含已完成',
      exportJsonTitle: '导出完整结构化 JSON',
      exportCsvTitle: '导出 Excel 兼容 CSV (UTF-8 BOM)',
      exportZipTitle: '打包 JSON + 总 CSV + 分清单 CSV',
      searchPlaceholder: '搜索任务...',
      filterListAria: '按清单筛选',
      filterStatusAria: '按状态筛选',
      allLists: '全部清单',
      allStatus: '全部状态',
      statusActive: '未完成',
      statusCompleted: '已完成',
      onlyImportant: '★ 重要',
      hasDueDate: '有截止',
      emptySyncPrompt: '左侧已勾选全部清单，拉取后可在此预览或直接导出。',
      quickSync: '立即拉取任务',
      colList: '清单',
      colTitle: '标题',
      colStatus: '状态',
      colImportance: '重要',
      colDue: '截止',
      colUpdated: '更新',
      noMatchTasks: '无匹配任务',
      untitledTask: '(无标题)',
      attachmentBadge: '附件 {n}',
      pageSizeAria: '每页条数',
      perPage50: '50 / 页',
      perPage100: '100 / 页',
      perPage200: '200 / 页',
      firstPage: '首页',
      prevPage: '上一页',
      nextPage: '下一页',
      lastPage: '尾页',
      pageNumberAria: '页码',
      jumpBtn: '跳转',
      paginationInfo: '共 {total} 条 · {page}/{pages} 页',
      drawerAria: '任务详情',
      closeAria: '关闭',
      lightboxAria: 'Graph Explorer 图解',
      lightboxCaption: '1. Modify Permissions → 2. Consent Tasks.Read → 3. 复制 Access token',
      closePreviewAria: '关闭预览',
      drawerBasic: '基本信息',
      drawerStatus: '状态',
      drawerImportance: '重要程度',
      drawerDue: '截止',
      drawerReminder: '提醒',
      drawerRecurrence: '重复',
      drawerCreated: '创建',
      drawerCompleted: '完成',
      drawerUpdated: '更新',
      drawerBody: '备注',
      drawerChecklist: '子步骤 ({n})',
      drawerLinked: '关联来源 ({n})',
      drawerAttachments: '附件 ({n})',
      drawerRawJson: '原始 JSON',
      viewJson: '查看 JSON',
      reminderOn: '已开启',
      impHigh: '高',
      impLow: '低',
      impNormal: '普通',
      everyN: '每 {n}',
      dayOfMonth: '第 {n} 天',
      fromDate: '自 {d}',
      untilDate: '至 {d}',
      warningsText: '{n} 条子项告警（见导出 JSON）',
      syncStarting: '准备拉取清单...',
      syncTasksProgress: '拉取任务中 ({completed}/{total}) · {tasks} 条',
      syncDetailsProgress: '拉取子步骤与详情 ({completed}/{total})',
      syncDone: '同步完成：{lists} 个清单，{tasks} 条任务',
      syncCancelled: '同步已取消',
      syncError: '同步失败：{err}',
      toastConnected: '已连接',
      toastSignedOut: '已退出',
      toastEmptyToken: '请粘贴有效的 Access token',
      toastSelectList: '请先选择清单',
      toastInvalidPage: '请输入 1 - {max}',
      toastInitFailed: '初始化失败：{msg}',
      connectedFallback: '已连接',
      localTimezoneLabel: '本地时区',
    },
    en: {
      pageTitle: 'Microsoft To Do Exporter',
      brandTag: 'Local Export',
      viewGuideTitle: 'View visual guide',
      signOut: 'Sign out',
      heroTitle: 'Microsoft To Do Exporter',
      heroSubtitle: 'Back up all your To Do lists and subtasks to JSON, CSV, or ZIP locally.',
      stepsAria: 'Steps',
      step1: 'Sign in & open Modify Permissions',
      step2: 'Consent Tasks.Read',
      step3: 'Copy Access token',
      openGraphExplorer: 'Open Graph Explorer ↗',
      clickToZoom: 'Click to enlarge',
      guideAlt: 'Graph Explorer guide (1 Modify Permissions, 2 Consent Tasks.Read, 3 Copy Access token)',
      tokenPlaceholder: 'Paste Access token copied from Graph Explorer...',
      tokenAria: 'Access token',
      connect: 'Connect',
      rememberToken: 'Remember',
      localOnlyNote: 'Read-only Tasks.Read scope · Processed 100% locally',
      listsTitle: 'Lists',
      selectAll: 'All',
      invertSelect: 'Invert',
      refresh: 'Refresh',
      loading: 'Loading...',
      loadFailed: 'Failed to load: {msg}',
      noLists: 'No lists found',
      unnamed: '(Untitled)',
      dedupNote: 'Auto-hid {n} duplicate default list(s)',
      selectedCount: '{n} / {total} selected',
      filterListTip: 'Filter "{name}"',
      syncTasks: 'Fetch Tasks',
      cancel: 'Cancel',
      statListsLabel: 'Lists',
      statTasksLabel: 'Tasks',
      statActiveLabel: 'Active',
      statCompletedLabel: 'Completed',
      includeCompleted: 'Include completed',
      exportJsonTitle: 'Export full structured JSON',
      exportCsvTitle: 'Export Excel-compatible CSV (UTF-8 BOM)',
      exportZipTitle: 'Download ZIP (JSON + combined CSV + per-list CSVs)',
      searchPlaceholder: 'Search tasks...',
      filterListAria: 'Filter by list',
      filterStatusAria: 'Filter by status',
      allLists: 'All lists',
      allStatus: 'All status',
      statusActive: 'Active',
      statusCompleted: 'Completed',
      onlyImportant: '★ Important',
      hasDueDate: 'Has due date',
      emptySyncPrompt: 'All lists on the left are selected. Fetch tasks to preview or export.',
      quickSync: 'Fetch Tasks Now',
      colList: 'List',
      colTitle: 'Title',
      colStatus: 'Status',
      colImportance: 'Priority',
      colDue: 'Due',
      colUpdated: 'Updated',
      noMatchTasks: 'No matching tasks',
      untitledTask: '(Untitled)',
      attachmentBadge: '{n} file(s)',
      pageSizeAria: 'Rows per page',
      perPage50: '50 / page',
      perPage100: '100 / page',
      perPage200: '200 / page',
      firstPage: 'First page',
      prevPage: 'Previous page',
      nextPage: 'Next page',
      lastPage: 'Last page',
      pageNumberAria: 'Page number',
      jumpBtn: 'Go',
      paginationInfo: '{total} tasks · Page {page}/{pages}',
      drawerAria: 'Task details',
      closeAria: 'Close',
      lightboxAria: 'Graph Explorer visual guide',
      lightboxCaption: '1. Modify Permissions → 2. Consent Tasks.Read → 3. Copy Access token',
      closePreviewAria: 'Close preview',
      drawerBasic: 'Details',
      drawerStatus: 'Status',
      drawerImportance: 'Priority',
      drawerDue: 'Due',
      drawerReminder: 'Reminder',
      drawerRecurrence: 'Recurrence',
      drawerCreated: 'Created',
      drawerCompleted: 'Completed',
      drawerUpdated: 'Updated',
      drawerBody: 'Notes',
      drawerChecklist: 'Subtasks ({n})',
      drawerLinked: 'Linked resources ({n})',
      drawerAttachments: 'Attachments ({n})',
      drawerRawJson: 'Raw JSON',
      viewJson: 'View JSON',
      reminderOn: 'Enabled',
      impHigh: 'High',
      impLow: 'Low',
      impNormal: 'Normal',
      everyN: 'every {n}',
      dayOfMonth: 'day {n}',
      fromDate: 'from {d}',
      untilDate: 'until {d}',
      warningsText: '{n} sub-item warning(s) (saved in JSON)',
      syncStarting: 'Preparing sync...',
      syncTasksProgress: 'Fetching lists ({completed}/{total}) · {tasks} tasks',
      syncDetailsProgress: 'Fetching subtasks & links ({completed}/{total})',
      syncDone: 'Synced {lists} lists, {tasks} tasks',
      syncCancelled: 'Sync cancelled',
      syncError: 'Sync failed: {err}',
      toastConnected: 'Connected',
      toastSignedOut: 'Signed out',
      toastEmptyToken: 'Please paste a valid Access token',
      toastSelectList: 'Select at least one list',
      toastInvalidPage: 'Enter 1 - {max}',
      toastInitFailed: 'Init failed: {msg}',
      connectedFallback: 'Connected',
      localTimezoneLabel: 'Local TZ',
    },
  };

  function detectInitialLang() {
    try {
      const saved = localStorage.getItem(LANG_STORAGE_KEY);
      if (saved === 'en' || saved === 'zh') return saved;
    } catch {
      // Ignore storage failures
    }
    return 'zh';
  }

  const state = {
    lang: detectInitialLang(),
    auth: null,
    timezone: '',
    lists: [],
    deduplicatedCount: 0,
    selectedListIds: new Set(),
    snapshot: null,
    filteredRows: [],
    page: 1,
    pageSize: 100,
    sse: null,
    lifecycleES: null,
    lastSyncStatus: null,
    openDrawerItem: null,
  };

  const $ = (id) => document.getElementById(id);

  function t(key, vars = null) {
    const dict = I18N[state.lang] || I18N.zh;
    let str = dict[key] ?? I18N.zh[key] ?? key;
    if (vars) {
      for (const [k, v] of Object.entries(vars)) {
        str = str.replaceAll(`{${k}}`, String(v));
      }
    }
    return str;
  }

  function applyStaticI18n() {
    document.documentElement.lang = state.lang === 'en' ? 'en' : 'zh-CN';
    document.title = t('pageTitle');

    document.querySelectorAll('.lang-btn').forEach((btn) => {
      btn.classList.toggle('active', btn.dataset.lang === state.lang);
    });

    document.querySelectorAll('[data-i18n]').forEach((el) => {
      el.textContent = t(el.dataset.i18n);
    });
    document.querySelectorAll('[data-i18n-placeholder]').forEach((el) => {
      el.placeholder = t(el.dataset.i18nPlaceholder);
    });
    document.querySelectorAll('[data-i18n-title]').forEach((el) => {
      el.title = t(el.dataset.i18nTitle);
    });
    document.querySelectorAll('[data-i18n-aria]').forEach((el) => {
      el.setAttribute('aria-label', t(el.dataset.i18nAria));
    });

    const img = $('guide-preview-img');
    if (img) img.alt = t('guideAlt');
  }

  function setLanguage(lang) {
    if (lang !== 'zh' && lang !== 'en') return;
    state.lang = lang;
    try {
      localStorage.setItem(LANG_STORAGE_KEY, lang);
    } catch {
      // Ignore storage failures
    }
    applyStaticI18n();
    applyAuthUI();
    renderLists();
    populateListFilterOptions();
    renderStats();
    applyFiltersAndRenderTable(false);
    if (state.lastSyncStatus) {
      renderSyncProgress(state.lastSyncStatus);
    }
    if (state.openDrawerItem && !$('task-drawer').classList.contains('hidden')) {
      openDrawer(state.openDrawerItem.list, state.openDrawerItem.task);
    }
  }

  function showToast(message, type = 'info') {
    const container = $('toast-container');
    const el = document.createElement('div');
    el.className = `toast ${type}`;
    el.textContent = message;
    container.appendChild(el);
    setTimeout(() => el.remove(), 4000);
  }

  async function apiFetch(url, options = {}) {
    const opts = { ...options };
    const headers = { 'X-Lang': state.lang, ...(opts.headers || {}) };
    if (opts.body && typeof opts.body !== 'string') {
      headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(opts.body);
    }
    opts.headers = headers;
    const resp = await fetch(url, opts);
    const contentType = resp.headers.get('Content-Type') || '';
    const data = contentType.includes('application/json')
      ? await resp.json()
      : { error: await resp.text() };
    if (!resp.ok) {
      throw new Error((data && data.error) || `HTTP ${resp.status}`);
    }
    return data;
  }

  function sanitizeHTMLBody(body) {
    if (!body || !body.content) return '';
    if ((body.contentType || '').toLowerCase() !== 'html') {
      return body.content.trim();
    }
    const doc = new DOMParser().parseFromString(body.content, 'text/html');
    doc.querySelectorAll('style, script, head').forEach((n) => n.remove());
    return (doc.body ? doc.body.textContent : '')
      .replace(/\u00a0/g, ' ')
      .replace(/\n{3,}/g, '\n\n')
      .trim();
  }

  function pad2(n) {
    return String(n).padStart(2, '0');
  }

  function formatLocalDateObj(d) {
    return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}:${pad2(d.getSeconds())}`;
  }

  function formatDateDisplay(dt, dateOnly = false) {
    if (!dt || !dt.dateTime) return '';
    const raw = dt.dateTime.trim();
    if (raw.length === 10) return raw;

    if (raw.endsWith('Z') || /[+-]\d{2}:\d{2}$/.test(raw)) {
      const parsed = new Date(raw);
      if (!Number.isNaN(parsed.getTime())) {
        if (dateOnly && parsed.getHours() === 0 && parsed.getMinutes() === 0 && parsed.getSeconds() === 0) {
          return `${parsed.getFullYear()}-${pad2(parsed.getMonth() + 1)}-${pad2(parsed.getDate())}`;
        }
        return formatLocalDateObj(parsed);
      }
    }

    const base = raw.split('.')[0];
    if (base.length >= 19 && base[10] === 'T') {
      const dPart = base.slice(0, 10);
      const tPart = base.slice(11, 19);
      if (dateOnly && tPart === '00:00:00') return dPart;
      return `${dPart} ${tPart}`;
    }
    return raw;
  }

  function formatISOShort(str) {
    if (!str) return '';
    const s = str.trim();
    const d = new Date(s);
    if (!Number.isNaN(d.getTime()) && (s.endsWith('Z') || /[+-]\d{2}:\d{2}$/.test(s))) {
      return formatLocalDateObj(d);
    }
    if (s.length >= 19 && s[10] === 'T') {
      return `${s.slice(0, 10)} ${s.slice(11, 19)}`;
    }
    return s;
  }

  function formatRecurrence(r) {
    if (!r || !r.pattern || !r.pattern.type) return '';
    const p = r.pattern;
    const parts = [];
    if (p.interval) parts.push(t('everyN', { n: p.interval }));
    if (Array.isArray(p.daysOfWeek) && p.daysOfWeek.length) parts.push(p.daysOfWeek.join(', '));
    if (p.dayOfMonth) parts.push(t('dayOfMonth', { n: p.dayOfMonth }));
    let out = `${p.type}${parts.length ? ` (${parts.join(' · ')})` : ''}`;
    if (r.range && r.range.startDate) {
      out += ` · ${t('fromDate', { d: r.range.startDate })}`;
      if (r.range.endDate && r.range.endDate !== '0001-01-01') {
        out += ` ${t('untilDate', { d: r.range.endDate })}`;
      }
    }
    return out;
  }

  function humanSize(bytes) {
    if (!bytes) return '';
    if (bytes >= 1 << 20) return `${(bytes / (1 << 20)).toFixed(1)} MB`;
    if (bytes >= 1 << 10) return `${(bytes / (1 << 10)).toFixed(1)} KB`;
    return `${bytes} B`;
  }

  function isSafeHttpUrl(raw) {
    try {
      const u = new URL(raw);
      return u.protocol === 'http:' || u.protocol === 'https:';
    } catch {
      return false;
    }
  }

  function applyAuthUI() {
    const auth = state.auth;
    const authed = Boolean(auth && auth.authenticated);

    $('auth-view').classList.toggle('hidden', authed);
    $('workspace-view').classList.toggle('hidden', !authed);
    $('header-auth-bar').classList.toggle('hidden', !authed);

    if (authed) {
      const name = (auth.user && (auth.user.displayName || auth.user.email)) || t('connectedFallback');
      $('header-user-name').textContent = name;
      $('header-tz-tag').textContent = state.timezone || t('localTimezoneLabel');
    }
  }

  async function refreshAuthStatus() {
    const data = await apiFetch('/api/auth/status');
    state.auth = data.status;
    state.timezone = data.timezone || '';
    applyAuthUI();
    if (state.auth.authenticated) {
      await Promise.all([loadLists(), loadSnapshot()]);
      connectSSE();
    } else {
      closeSSE();
    }
  }

  async function loadLists() {
    const container = $('lists-container');
    container.textContent = '';
    const loading = document.createElement('p');
    loading.className = 'muted small';
    loading.textContent = t('loading');
    container.appendChild(loading);

    try {
      const data = await apiFetch('/api/lists');
      state.lists = data.lists || [];
      state.deduplicatedCount = data.deduplicatedCount || 0;

      if (state.selectedListIds.size === 0) {
        state.lists.forEach((l) => state.selectedListIds.add(l.id));
      } else {
        const valid = new Set(state.lists.map((l) => l.id));
        for (const id of Array.from(state.selectedListIds)) {
          if (!valid.has(id)) state.selectedListIds.delete(id);
        }
      }
      renderLists();
    } catch (err) {
      container.textContent = '';
      const p = document.createElement('p');
      p.className = 'muted small';
      p.textContent = t('loadFailed', { msg: err.message });
      container.appendChild(p);
      showToast(err.message, 'error');
    }
  }

  function renderLists() {
    const dedupEl = $('dedup-note');
    if (state.deduplicatedCount > 0) {
      dedupEl.textContent = t('dedupNote', { n: state.deduplicatedCount });
      dedupEl.classList.remove('hidden');
    } else {
      dedupEl.classList.add('hidden');
    }

    const container = $('lists-container');
    container.textContent = '';

    const countByListId = new Map();
    if (state.snapshot && Array.isArray(state.snapshot.lists)) {
      state.snapshot.lists.forEach((l) => countByListId.set(l.id, (l.tasks || []).length));
    }

    if (state.lists.length === 0) {
      const empty = document.createElement('p');
      empty.className = 'muted small';
      empty.textContent = t('noLists');
      container.appendChild(empty);
      updateSelectedHint();
      return;
    }

    state.lists.forEach((list) => {
      const row = document.createElement('label');
      row.className = 'list-item';

      const cb = document.createElement('input');
      cb.type = 'checkbox';
      cb.checked = state.selectedListIds.has(list.id);
      cb.addEventListener('change', () => {
        if (cb.checked) state.selectedListIds.add(list.id);
        else state.selectedListIds.delete(list.id);
        updateSelectedHint();
        updateExportButtons();
      });

      const name = document.createElement('span');
      name.className = 'list-item-name';
      name.textContent = list.displayName || t('unnamed');
      name.title = list.displayName || '';

      row.append(cb, name);

      if (countByListId.has(list.id)) {
        const countBtn = document.createElement('button');
        countBtn.type = 'button';
        countBtn.className = 'count-jump-btn';
        countBtn.textContent = String(countByListId.get(list.id));
        countBtn.title = t('filterListTip', { name: list.displayName || '' });
        countBtn.addEventListener('click', (e) => {
          e.preventDefault();
          e.stopPropagation();
          $('filter-list').value = list.id;
          state.page = 1;
          applyFiltersAndRenderTable(true);
        });
        row.appendChild(countBtn);
      }

      container.appendChild(row);
    });

    updateSelectedHint();
    updateExportButtons();
  }

  function updateSelectedHint() {
    $('selected-lists-hint').textContent = t('selectedCount', {
      n: state.selectedListIds.size,
      total: state.lists.length,
    });
  }

  function updateExportButtons() {
    const enabled = Boolean(state.snapshot) && state.selectedListIds.size > 0;
    $('btn-export-json').disabled = !enabled;
    $('btn-export-csv').disabled = !enabled;
    $('btn-export-zip').disabled = !enabled;
  }

  function populateListFilterOptions() {
    const sel = $('filter-list');
    const prev = sel.value;
    sel.textContent = '';

    const allOpt = document.createElement('option');
    allOpt.value = 'all';
    allOpt.textContent = t('allLists');
    sel.appendChild(allOpt);

    if (state.snapshot && Array.isArray(state.snapshot.lists)) {
      state.snapshot.lists.forEach((l) => {
        const opt = document.createElement('option');
        opt.value = l.id;
        opt.textContent = `${l.displayName || t('unnamed')} (${(l.tasks || []).length})`;
        sel.appendChild(opt);
      });
    }

    const exists = Array.from(sel.options).some((o) => o.value === prev);
    sel.value = exists ? prev : 'all';
  }

  async function loadSnapshot() {
    const data = await apiFetch('/api/snapshot');
    if (data && data.synced && data.bundle) {
      state.snapshot = data.bundle;
      if (state.snapshot.timezone) {
        state.timezone = state.snapshot.timezone;
        $('header-tz-tag').textContent = state.timezone;
      }
    } else {
      state.snapshot = null;
    }
    populateListFilterOptions();
    renderStats();
    renderLists();
    applyFiltersAndRenderTable(false);
  }

  function renderStats() {
    const s = state.snapshot && state.snapshot.summary;
    $('stat-lists').textContent = s ? String(s.listCount) : '0';
    $('stat-tasks').textContent = s ? String(s.taskCount) : '0';
    $('stat-active').textContent = s ? String(s.activeCount) : '0';
    $('stat-completed').textContent = s ? String(s.completedCount) : '0';
    updateExportButtons();
  }

  function goToPage(targetPage) {
    const totalPages = Math.max(1, Math.ceil(state.filteredRows.length / state.pageSize));
    state.page = Math.max(1, Math.min(totalPages, targetPage));
    applyFiltersAndRenderTable(true);
  }

  function renderPageNumbers(totalPages) {
    const container = $('page-numbers');
    container.textContent = '';

    const pages = [];
    if (totalPages <= 7) {
      for (let i = 1; i <= totalPages; i++) pages.push(i);
    } else {
      pages.push(1);
      if (state.page > 3) pages.push('...');
      const start = Math.max(2, state.page - 1);
      const end = Math.min(totalPages - 1, state.page + 1);
      for (let i = start; i <= end; i++) pages.push(i);
      if (state.page < totalPages - 2) pages.push('...');
      pages.push(totalPages);
    }

    pages.forEach((p) => {
      if (p === '...') {
        const span = document.createElement('span');
        span.className = 'page-ellipsis';
        span.textContent = '…';
        container.appendChild(span);
        return;
      }
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = `btn btn-ghost btn-xs page-num-btn ${p === state.page ? 'active' : ''}`;
      btn.textContent = String(p);
      btn.addEventListener('click', () => goToPage(p));
      container.appendChild(btn);
    });
  }

  function applyFiltersAndRenderTable(scrollIntoView = false) {
    const tbody = $('tasks-tbody');
    tbody.textContent = '';

    const hasSnapshot = Boolean(state.snapshot && Array.isArray(state.snapshot.lists));
    $('empty-sync-box').classList.toggle('hidden', hasSnapshot);
    $('table-wrap').classList.toggle('hidden', !hasSnapshot);

    if (!hasSnapshot) {
      $('pagination-bar').classList.add('hidden');
      return;
    }

    const keyword = $('filter-search').value.trim().toLowerCase();
    const listFilter = $('filter-list').value;
    const statusFilter = $('filter-status').value;
    const onlyImportant = $('filter-important').checked;
    const onlyDue = $('filter-due').checked;

    const rows = [];
    state.snapshot.lists.forEach((list) => {
      if (listFilter !== 'all' && list.id !== listFilter) return;
      (list.tasks || []).forEach((task) => {
        if (statusFilter === 'active' && task.status === 'completed') return;
        if (statusFilter === 'completed' && task.status !== 'completed') return;
        if (onlyImportant && task.importance !== 'high') return;
        if (onlyDue && (!task.dueDateTime || !task.dueDateTime.dateTime)) return;

        if (keyword) {
          const hay = [
            list.displayName || '',
            task.title || '',
            sanitizeHTMLBody(task.body),
            ...(task.categories || []),
            ...(task.checklistItems || []).map((c) => c.displayName || ''),
          ].join('\n').toLowerCase();
          if (!hay.includes(keyword)) return;
        }
        rows.push({ list, task });
      });
    });

    state.filteredRows = rows;
    const totalPages = Math.max(1, Math.ceil(rows.length / state.pageSize));
    if (state.page > totalPages) state.page = totalPages;

    if (rows.length === 0) {
      const tr = document.createElement('tr');
      const td = document.createElement('td');
      td.colSpan = 6;
      td.className = 'empty-cell';
      td.textContent = t('noMatchTasks');
      tr.appendChild(td);
      tbody.appendChild(tr);
      $('pagination-bar').classList.add('hidden');
      return;
    }

    const start = (state.page - 1) * state.pageSize;
    const slice = rows.slice(start, start + state.pageSize);

    slice.forEach(({ list, task }) => {
      const tr = document.createElement('tr');
      tr.addEventListener('click', () => openDrawer(list, task));

      const tdList = document.createElement('td');
      tdList.textContent = list.displayName || '';

      const tdTitle = document.createElement('td');
      const titleDiv = document.createElement('div');
      titleDiv.className = task.status === 'completed' ? 'task-title-main task-title-done' : 'task-title-main';
      titleDiv.textContent = task.title || t('untitledTask');
      tdTitle.appendChild(titleDiv);

      const metaPills = document.createElement('div');
      metaPills.className = 'task-meta-pills';
      if (Array.isArray(task.checklistItems) && task.checklistItems.length > 0) {
        const done = task.checklistItems.filter((c) => c.isChecked).length;
        const p = document.createElement('span');
        p.className = 'pill pill-muted';
        p.textContent = `${done}/${task.checklistItems.length}`;
        metaPills.appendChild(p);
      }
      if (task.hasAttachments || (Array.isArray(task.attachments) && task.attachments.length > 0)) {
        const p = document.createElement('span');
        p.className = 'pill pill-info';
        p.textContent = t('attachmentBadge', { n: (task.attachments || []).length || 1 });
        metaPills.appendChild(p);
      }
      if (task.recurrence && task.recurrence.pattern && task.recurrence.pattern.type) {
        const p = document.createElement('span');
        p.className = 'pill pill-muted';
        p.textContent = task.recurrence.pattern.type;
        metaPills.appendChild(p);
      }
      if (Array.isArray(task.categories)) {
        task.categories.forEach((cat) => {
          const p = document.createElement('span');
          p.className = 'pill pill-warning';
          p.textContent = cat;
          metaPills.appendChild(p);
        });
      }
      if (metaPills.childElementCount > 0) {
        tdTitle.appendChild(metaPills);
      }

      const tdStatus = document.createElement('td');
      const stPill = document.createElement('span');
      stPill.className = task.status === 'completed' ? 'pill pill-success' : 'pill pill-info';
      stPill.textContent = task.status === 'completed' ? t('statusCompleted') : t('statusActive');
      tdStatus.appendChild(stPill);

      const tdImp = document.createElement('td');
      if (task.importance === 'high') {
        const impPill = document.createElement('span');
        impPill.className = 'pill pill-warning';
        impPill.textContent = '★';
        tdImp.appendChild(impPill);
      } else {
        tdImp.textContent = '-';
      }

      const tdDue = document.createElement('td');
      tdDue.textContent = formatDateDisplay(task.dueDateTime, true) || '-';

      const tdMod = document.createElement('td');
      tdMod.textContent = formatISOShort(task.lastModifiedDateTime) || '-';

      tr.append(tdList, tdTitle, tdStatus, tdImp, tdDue, tdMod);
      tbody.appendChild(tr);
    });

    $('pagination-bar').classList.remove('hidden');
    $('pagination-info').textContent = t('paginationInfo', {
      total: rows.length,
      page: state.page,
      pages: totalPages,
    });
    $('btn-page-first').disabled = state.page <= 1;
    $('btn-page-prev').disabled = state.page <= 1;
    $('btn-page-next').disabled = state.page >= totalPages;
    $('btn-page-last').disabled = state.page >= totalPages;
    $('page-jump-input').max = String(totalPages);
    $('page-jump-input').placeholder = String(state.page);
    renderPageNumbers(totalPages);

    if (scrollIntoView) {
      $('table-panel').scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }
  }

  function openDrawer(list, task) {
    state.openDrawerItem = { list, task };
    $('drawer-list-badge').textContent = list.displayName || '';
    $('drawer-title').textContent = task.title || t('untitledTask');
    const body = $('drawer-body');
    body.textContent = '';

    const addSection = (heading, buildContent) => {
      const sec = document.createElement('div');
      sec.className = 'detail-section';
      const h4 = document.createElement('h4');
      h4.textContent = heading;
      sec.appendChild(h4);
      buildContent(sec);
      body.appendChild(sec);
    };

    const impLabel = task.importance === 'high' ? t('impHigh') : (task.importance === 'low' ? t('impLow') : t('impNormal'));

    addSection(t('drawerBasic'), (sec) => {
      const grid = document.createElement('div');
      grid.className = 'kv-grid';
      const pairs = [
        [t('drawerStatus'), task.status === 'completed' ? t('statusCompleted') : t('statusActive')],
        [t('drawerImportance'), impLabel],
        [t('drawerDue'), formatDateDisplay(task.dueDateTime, true) || '-'],
        [t('drawerReminder'), task.isReminderOn ? (formatDateDisplay(task.reminderDateTime) || t('reminderOn')) : '-'],
        [t('drawerRecurrence'), formatRecurrence(task.recurrence) || '-'],
        [t('drawerCreated'), formatISOShort(task.createdDateTime) || '-'],
        [t('drawerCompleted'), formatDateDisplay(task.completedDateTime) || '-'],
        [t('drawerUpdated'), formatISOShort(task.lastModifiedDateTime) || '-'],
      ];
      pairs.forEach(([k, v]) => {
        const kEl = document.createElement('span');
        kEl.className = 'muted';
        kEl.textContent = k;
        const vEl = document.createElement('span');
        vEl.textContent = v;
        grid.append(kEl, vEl);
      });
      sec.appendChild(grid);
    });

    const cleanNote = sanitizeHTMLBody(task.body);
    if (cleanNote) {
      addSection(t('drawerBody'), (sec) => {
        const box = document.createElement('div');
        box.className = 'detail-box';
        box.textContent = cleanNote;
        sec.appendChild(box);
      });
    }

    if (Array.isArray(task.checklistItems) && task.checklistItems.length > 0) {
      addSection(t('drawerChecklist', { n: task.checklistItems.length }), (sec) => {
        const ul = document.createElement('ul');
        ul.className = 'checklist-ul';
        task.checklistItems.forEach((item) => {
          const li = document.createElement('li');
          const icon = document.createElement('span');
          icon.textContent = item.isChecked ? '☑' : '☐';
          const text = document.createElement('span');
          text.textContent = item.displayName || '';
          if (item.isChecked) text.className = 'task-title-done';
          li.append(icon, text);
          ul.appendChild(li);
        });
        sec.appendChild(ul);
      });
    }

    if (Array.isArray(task.linkedResources) && task.linkedResources.length > 0) {
      addSection(t('drawerLinked', { n: task.linkedResources.length }), (sec) => {
        const ul = document.createElement('ul');
        ul.className = 'checklist-ul';
        task.linkedResources.forEach((res) => {
          const li = document.createElement('li');
          if (res.webUrl && isSafeHttpUrl(res.webUrl)) {
            const a = document.createElement('a');
            a.href = res.webUrl;
            a.target = '_blank';
            a.rel = 'noopener noreferrer';
            a.textContent = res.displayName || res.applicationName || res.webUrl;
            li.appendChild(a);
          } else {
            const span = document.createElement('span');
            span.textContent = res.displayName || res.applicationName || res.id;
            li.appendChild(span);
          }
          ul.appendChild(li);
        });
        sec.appendChild(ul);
      });
    }

    if (Array.isArray(task.attachments) && task.attachments.length > 0) {
      addSection(t('drawerAttachments', { n: task.attachments.length }), (sec) => {
        const ul = document.createElement('ul');
        ul.className = 'checklist-ul';
        task.attachments.forEach((att) => {
          const li = document.createElement('li');
          li.textContent = `${att.name}${att.size ? ` (${humanSize(att.size)})` : ''}`;
          ul.appendChild(li);
        });
        sec.appendChild(ul);
      });
    }

    addSection(t('drawerRawJson'), (sec) => {
      const details = document.createElement('details');
      const summary = document.createElement('summary');
      summary.textContent = t('viewJson');
      summary.style.cursor = 'pointer';
      const pre = document.createElement('pre');
      pre.className = 'raw-json';
      pre.textContent = JSON.stringify(task, null, 2);
      details.append(summary, pre);
      sec.appendChild(details);
    });

    $('drawer-backdrop').classList.remove('hidden');
    $('task-drawer').classList.remove('hidden');
  }

  function closeDrawer() {
    state.openDrawerItem = null;
    $('drawer-backdrop').classList.add('hidden');
    $('task-drawer').classList.add('hidden');
  }

  function openLightbox() {
    const lb = $('image-lightbox');
    lb.classList.add('entering');
    $('lightbox-backdrop').classList.remove('hidden');
    lb.classList.remove('hidden');
    requestAnimationFrame(() => lb.classList.remove('entering'));
  }

  function closeLightbox() {
    $('lightbox-backdrop').classList.add('hidden');
    $('image-lightbox').classList.add('hidden');
  }

  function formatProgressMessage(st) {
    if (st.state === 'error') {
      return t('syncError', { err: st.error || st.message || '' });
    }
    if (st.state === 'cancelled') {
      return t('syncCancelled');
    }
    if (st.state === 'done') {
      return t('syncDone', { lists: st.listsSynced || 0, tasks: st.tasksSynced || 0 });
    }
    if (st.phase === 'details') {
      return t('syncDetailsProgress', { completed: st.completed || 0, total: st.total || 0 });
    }
    if (st.phase === 'tasks') {
      return t('syncTasksProgress', {
        completed: st.completed || 0,
        total: st.total || 0,
        tasks: st.tasksSynced || 0,
      });
    }
    return t('syncStarting');
  }

  function renderSyncProgress(st) {
    const running = st.state === 'running';
    $('btn-sync').disabled = running;
    $('btn-quick-sync').disabled = running;
    $('btn-sync-cancel').classList.toggle('hidden', !running);

    if (st.state === 'idle') {
      $('progress-panel').classList.add('hidden');
      return;
    }

    $('progress-panel').classList.remove('hidden');
    let pct = 0;
    if (st.state === 'done') pct = 100;
    else if (st.total > 0) pct = Math.min(98, Math.round((st.completed / st.total) * 100));
    $('progress-bar').style.width = `${pct}%`;
    $('progress-text').textContent = formatProgressMessage(st);

    const warnBanner = $('warnings-badge');
    if (st.warningCount > 0) {
      warnBanner.classList.remove('hidden');
      warnBanner.textContent = t('warningsText', { n: st.warningCount });
    } else {
      warnBanner.classList.add('hidden');
    }
  }

  // SSE Progress
  function connectSSE() {
    closeSSE();
    const es = new EventSource('/api/sync/events');
    es.addEventListener('progress', (ev) => {
      try {
        handleSyncProgress(JSON.parse(ev.data));
      } catch {
        // Ignore malformed event
      }
    });
    state.sse = es;
  }

  function closeSSE() {
    if (state.sse) {
      state.sse.close();
      state.sse = null;
    }
  }

  function connectLifecycle() {
    if (state.lifecycleES) return;
    const es = new EventSource('/api/lifecycle');
    state.lifecycleES = es;
  }

  function closeAllStreams() {
    closeSSE();
    if (state.lifecycleES) {
      state.lifecycleES.close();
      state.lifecycleES = null;
    }
  }

  let lastDoneJobId = '';
  function handleSyncProgress(st) {
    state.lastSyncStatus = st;
    renderSyncProgress(st);

    if (st.state === 'done' && st.jobId && st.jobId !== lastDoneJobId) {
      lastDoneJobId = st.jobId;
      loadSnapshot().catch(() => {});
      showToast(formatProgressMessage(st), 'success');
    } else if (st.state === 'error' && st.error) {
      showToast(st.error, 'error');
    }
  }

  function buildExportURL(format) {
    const ids = Array.from(state.selectedListIds);
    const includeCompleted = $('export-include-completed').checked;
    const params = new URLSearchParams();
    if (ids.length > 0 && ids.length < state.lists.length) {
      params.set('lists', ids.join(','));
    }
    params.set('includeCompleted', String(includeCompleted));
    return `/api/export/${format}?${params.toString()}`;
  }

  function triggerDownload(format) {
    if (state.selectedListIds.size === 0) {
      showToast(t('toastSelectList'), 'error');
      return;
    }
    const a = document.createElement('a');
    a.href = buildExportURL(format);
    a.download = '';
    document.body.appendChild(a);
    a.click();
    a.remove();
  }

  async function triggerSync() {
    const listIds = Array.from(state.selectedListIds);
    if (listIds.length === 0) {
      showToast(t('toastSelectList'), 'error');
      return;
    }
    try {
      const st = await apiFetch('/api/sync', {
        method: 'POST',
        body: { listIds },
      });
      handleSyncProgress(st);
    } catch (err) {
      showToast(err.message, 'error');
    }
  }

  function bindEvents() {
    document.querySelectorAll('.lang-btn').forEach((btn) => {
      btn.addEventListener('click', () => setLanguage(btn.dataset.lang));
    });

    $('guide-preview-btn').addEventListener('click', openLightbox);
    $('btn-open-guide').addEventListener('click', openLightbox);
    $('btn-lightbox-close').addEventListener('click', closeLightbox);
    $('lightbox-backdrop').addEventListener('click', closeLightbox);

    $('token-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      const rawToken = $('manual-token-input').value.trim();
      if (!rawToken) {
        showToast(t('toastEmptyToken'), 'error');
        return;
      }
      const btn = $('btn-token-connect');
      btn.disabled = true;
      try {
        await apiFetch('/api/auth/token', {
          method: 'POST',
          body: {
            token: rawToken,
            remember: $('token-remember').checked,
          },
        });
        $('manual-token-input').value = '';
        showToast(t('toastConnected'), 'success');
        await refreshAuthStatus();
      } catch (err) {
        showToast(err.message, 'error');
      } finally {
        btn.disabled = false;
      }
    });

    $('btn-logout').addEventListener('click', async () => {
      await apiFetch('/api/auth/logout', { method: 'POST' }).catch(() => {});
      state.lists = [];
      state.deduplicatedCount = 0;
      state.selectedListIds.clear();
      state.snapshot = null;
      state.lastSyncStatus = null;
      lastDoneJobId = '';
      closeDrawer();
      await refreshAuthStatus();
      showToast(t('toastSignedOut'));
    });

    $('btn-refresh-lists').addEventListener('click', () => loadLists());

    $('btn-select-all').addEventListener('click', () => {
      state.lists.forEach((l) => state.selectedListIds.add(l.id));
      renderLists();
    });

    $('btn-invert-select').addEventListener('click', () => {
      state.lists.forEach((l) => {
        if (state.selectedListIds.has(l.id)) state.selectedListIds.delete(l.id);
        else state.selectedListIds.add(l.id);
      });
      renderLists();
    });

    $('btn-sync').addEventListener('click', triggerSync);
    $('btn-quick-sync').addEventListener('click', triggerSync);

    $('btn-sync-cancel').addEventListener('click', async () => {
      await apiFetch('/api/sync/cancel', { method: 'POST' }).catch(() => {});
    });

    $('btn-export-json').addEventListener('click', () => triggerDownload('json'));
    $('btn-export-csv').addEventListener('click', () => triggerDownload('csv'));
    $('btn-export-zip').addEventListener('click', () => triggerDownload('zip'));

    ['filter-search', 'filter-list', 'filter-status', 'filter-important', 'filter-due'].forEach((id) => {
      const ev = id === 'filter-search' ? 'input' : 'change';
      $(id).addEventListener(ev, () => {
        state.page = 1;
        applyFiltersAndRenderTable(false);
      });
    });

    $('page-size-select').addEventListener('change', (e) => {
      const parsed = Number.parseInt(e.target.value, 10);
      if (parsed > 0) {
        state.pageSize = parsed;
        state.page = 1;
        applyFiltersAndRenderTable(false);
      }
    });

    $('btn-page-first').addEventListener('click', () => goToPage(1));
    $('btn-page-prev').addEventListener('click', () => goToPage(state.page - 1));
    $('btn-page-next').addEventListener('click', () => goToPage(state.page + 1));
    $('btn-page-last').addEventListener('click', () => {
      const totalPages = Math.max(1, Math.ceil(state.filteredRows.length / state.pageSize));
      goToPage(totalPages);
    });

    $('page-jump-form').addEventListener('submit', (e) => {
      e.preventDefault();
      const val = Number.parseInt($('page-jump-input').value, 10);
      const totalPages = Math.max(1, Math.ceil(state.filteredRows.length / state.pageSize));
      if (Number.isNaN(val) || val < 1 || val > totalPages) {
        showToast(t('toastInvalidPage', { max: totalPages }), 'error');
        return;
      }
      $('page-jump-input').value = '';
      goToPage(val);
    });

    $('btn-drawer-close').addEventListener('click', closeDrawer);
    $('drawer-backdrop').addEventListener('click', closeDrawer);
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') {
        closeDrawer();
        closeLightbox();
      }
    });
    window.addEventListener('pagehide', closeAllStreams);
    window.addEventListener('beforeunload', closeAllStreams);
  }

  async function init() {
    applyStaticI18n();
    bindEvents();
    connectLifecycle();
    try {
      await refreshAuthStatus();
    } catch (err) {
      showToast(t('toastInitFailed', { msg: err.message }), 'error');
    }
  }

  init();
})();
