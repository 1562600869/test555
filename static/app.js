let currentReviewWord = null;
let showMastered = false;
let searchQuery = '';

async function fetchJSON(url, options = {}) {
    const response = await fetch(url, options);
    if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
    }
    return response.json();
}

function formatDate(dateStr) {
    const date = new Date(dateStr);
    const now = new Date();
    const diffMs = now - date;
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMs / 3600000);
    const diffDays = Math.floor(diffMs / 86400000);

    if (diffMins < 1) return '刚刚';
    if (diffMins < 60) return `${diffMins} 分钟前`;
    if (diffHours < 24) return `${diffHours} 小时前`;
    if (diffDays < 7) return `${diffDays} 天前`;

    return date.toLocaleDateString('zh-CN');
}

async function loadStats() {
    try {
        const stats = await fetchJSON('/api/stats');
        document.getElementById('totalCount').textContent = stats.total;
        document.getElementById('masteredCount').textContent = stats.mastered;
        document.getElementById('weekCount').textContent = stats.this_week;
        document.getElementById('unmasteredCount').textContent = stats.unmastered;
    } catch (error) {
        console.error('加载统计数据失败:', error);
    }
}

async function loadWords() {
    try {
        const params = new URLSearchParams();
        if (searchQuery) params.append('search', searchQuery);
        if (showMastered) params.append('include_mastered', 'true');

        const words = await fetchJSON(`/api/words?${params.toString()}`);
        renderWordList(words);
    } catch (error) {
        console.error('加载单词列表失败:', error);
    }
}

function renderWordList(words) {
    const wordList = document.getElementById('wordList');

    if (words.length === 0) {
        wordList.innerHTML = '<div class="empty-state">暂无单词，快去添加吧！</div>';
        return;
    }

    wordList.innerHTML = words.map(word => `
        <div class="word-item ${word.mastered ? 'mastered' : ''}" data-id="${word.id}">
            <div class="word-info">
                <div class="word-text">${escapeHtml(word.word)}</div>
                <div class="word-meaning">${escapeHtml(word.meaning)}</div>
                ${word.example ? `<div class="word-example">${escapeHtml(word.example)}</div>` : ''}
                <div class="word-date">${formatDate(word.created_at)}</div>
            </div>
            <div class="word-actions">
                ${word.mastered ? '<span class="mastered-badge">已掌握</span>' : ''}
                <button class="btn ${word.mastered ? 'btn-secondary' : 'btn-success'}" 
                        onclick="toggleWordMastered(${word.id}, ${word.mastered})">
                    ${word.mastered ? '取消掌握' : '标记掌握'}
                </button>
                <button class="btn btn-danger" onclick="deleteWord(${word.id})">删除</button>
            </div>
        </div>
    `).join('');
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

async function addWord(event) {
    event.preventDefault();

    const word = document.getElementById('wordInput').value.trim();
    const meaning = document.getElementById('meaningInput').value.trim();
    const example = document.getElementById('exampleInput').value.trim();

    if (!word || !meaning) {
        alert('请填写单词和释义');
        return;
    }

    try {
        await fetchJSON('/api/words', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ word, meaning, example })
        });

        document.getElementById('addForm').reset();
        loadWords();
        loadStats();
    } catch (error) {
        console.error('添加单词失败:', error);
        alert('添加失败，请重试');
    }
}

async function toggleWordMastered(id, currentMastered) {
    try {
        await fetchJSON(`/api/words/${id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                mastered: currentMastered ? 0 : 1
            })
        });

        loadWords();
        loadStats();
    } catch (error) {
        console.error('更新单词状态失败:', error);
        alert('操作失败，请重试');
    }
}

async function deleteWord(id) {
    if (!confirm('确定要删除这个单词吗？')) return;

    try {
        await fetchJSON(`/api/words/${id}`, {
            method: 'DELETE'
        });

        loadWords();
        loadStats();
    } catch (error) {
        console.error('删除单词失败:', error);
        alert('删除失败，请重试');
    }
}

async function getReviewWord() {
    try {
        const word = await fetchJSON('/api/words/review');

        if (word.message) {
            document.getElementById('reviewWord').textContent = '没有待复习的单词';
            document.getElementById('reviewMeaning').textContent = '';
            document.getElementById('reviewExample').textContent = '';
            document.getElementById('markMasteredBtn').style.display = 'none';
            currentReviewWord = null;
            return;
        }

        currentReviewWord = word;
        document.getElementById('reviewWord').textContent = word.word;
        document.getElementById('reviewMeaning').textContent = word.meaning;
        document.getElementById('reviewExample').textContent = word.example || '';
        document.getElementById('markMasteredBtn').style.display = 'inline-block';

        document.getElementById('flashcard').classList.remove('flipped');
    } catch (error) {
        console.error('获取复习单词失败:', error);
    }
}

function flipCard() {
    if (!currentReviewWord) {
        getReviewWord();
        return;
    }
    document.getElementById('flashcard').classList.toggle('flipped');
}

async function markCurrentMastered() {
    if (!currentReviewWord) return;

    try {
        await fetchJSON(`/api/words/${currentReviewWord.id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                ...currentReviewWord,
                mastered: 1
            })
        });

        loadStats();
        getReviewWord();
    } catch (error) {
        console.error('标记已掌握失败:', error);
        alert('操作失败，请重试');
    }
}

function searchWords() {
    searchQuery = document.getElementById('searchInput').value.trim();
    loadWords();
}

function toggleMasteredFilter() {
    showMastered = document.getElementById('showMastered').checked;
    loadWords();
}

document.addEventListener('DOMContentLoaded', () => {
    document.getElementById('addForm').addEventListener('submit', addWord);
    document.getElementById('showMastered').addEventListener('change', toggleMasteredFilter);

    loadStats();
    loadWords();
    getReviewWord();
});
