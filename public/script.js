document.getElementById('shortenForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    
    const urlInput = document.getElementById('originalUrl');
    const resultDiv = document.getElementById('result');
    const errorDiv = document.getElementById('error');
    const shortLink = document.getElementById('shortLink');

    // Reset UI
    resultDiv.classList.add('hidden');
    errorDiv.classList.add('hidden');
    errorDiv.textContent = '';

    const originalUrl = urlInput.value;

    try {
        const response = await fetch('/shorten', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ url: originalUrl }),
        });

        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || 'Something went wrong');
        }

        shortLink.href = data.short_url;
        shortLink.textContent = data.short_url;
        resultDiv.classList.remove('hidden');

    } catch (err) {
        errorDiv.textContent = err.message;
        errorDiv.classList.remove('hidden');
    }
});

function copyToClipboard() {
    const link = document.getElementById('shortLink').href;
    navigator.clipboard.writeText(link).then(() => {
        const btn = document.getElementById('copyBtn');
        const originalText = btn.textContent;
        btn.textContent = 'Copied!';
        setTimeout(() => {
            btn.textContent = originalText;
        }, 2000);
    });
}
