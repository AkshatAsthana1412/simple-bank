// Simple Bank Frontend JavaScript

const API_BASE_URL = 'http://localhost:8080';

// Utility function to show messages
function showMessage(elementId, message, type = 'success') {
    const element = document.getElementById(elementId);
    element.innerHTML = `
        <div class="alert alert-${type} alert-dismissible fade show" role="alert">
            ${message}
            <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
        </div>
    `;
}

// Utility function to clear messages
function clearMessage(elementId) {
    document.getElementById(elementId).innerHTML = '';
}

// Utility function to show loading state
function setLoading(button, isLoading) {
    if (isLoading) {
        button.disabled = true;
        button.innerHTML = '<span class="spinner-border spinner-border-sm me-2"></span>Loading...';
    } else {
        button.disabled = false;
        button.innerHTML = button.getAttribute('data-original-text') || 'Submit';
    }
}

// Create Account functionality
document.getElementById('createAccountForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    
    const ownerName = document.getElementById('ownerName').value;
    const currency = document.getElementById('currency').value;
    const submitButton = e.target.querySelector('button[type="submit"]');
    
    // Store original button text
    submitButton.setAttribute('data-original-text', submitButton.textContent);
    
    clearMessage('createAccountResult');
    setLoading(submitButton, true);
    
    try {
        const response = await fetch(`${API_BASE_URL}/accounts`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                owner: ownerName,
                currency: currency
            })
        });
        
        const data = await response.json();
        
        if (response.ok) {
            showMessage('createAccountResult', `
                <strong>Account Created Successfully!</strong><br>
                <div class="account-details mt-2">
                    <div class="detail-row">
                        <span class="detail-label">Account ID:</span>
                        <span class="detail-value">${data.id}</span>
                    </div>
                    <div class="detail-row">
                        <span class="detail-label">Owner:</span>
                        <span class="detail-value">${data.owner}</span>
                    </div>
                    <div class="detail-row">
                        <span class="detail-label">Currency:</span>
                        <span class="detail-value">${data.currency}</span>
                    </div>
                    <div class="detail-row">
                        <span class="detail-label">Balance:</span>
                        <span class="detail-value">$${data.balance}</span>
                    </div>
                </div>
            `, 'success');
            
            // Clear form
            e.target.reset();
        } else {
            showMessage('createAccountResult', `<strong>Error:</strong> ${data.error}`, 'danger');
        }
    } catch (error) {
        showMessage('createAccountResult', `<strong>Error:</strong> Failed to create account. Please check if the server is running.`, 'danger');
    } finally {
        setLoading(submitButton, false);
    }
});

// View Account functionality
document.getElementById('viewAccountForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    
    const accountId = document.getElementById('accountId').value;
    const submitButton = e.target.querySelector('button[type="submit"]');
    
    submitButton.setAttribute('data-original-text', submitButton.textContent);
    
    clearMessage('viewAccountResult');
    setLoading(submitButton, true);
    
    try {
        const response = await fetch(`${API_BASE_URL}/accounts/${accountId}`);
        const data = await response.json();
        
        if (response.ok) {
            showMessage('viewAccountResult', `
                <strong>Account Details</strong><br>
                <div class="account-details mt-2">
                    <div class="detail-row">
                        <span class="detail-label">Account ID:</span>
                        <span class="detail-value">${data.id}</span>
                    </div>
                    <div class="detail-row">
                        <span class="detail-label">Owner:</span>
                        <span class="detail-value">${data.owner}</span>
                    </div>
                    <div class="detail-row">
                        <span class="detail-label">Currency:</span>
                        <span class="detail-value">${data.currency}</span>
                    </div>
                    <div class="detail-row">
                        <span class="detail-label">Balance:</span>
                        <span class="detail-value">$${data.balance}</span>
                    </div>
                    <div class="detail-row">
                        <span class="detail-label">Created:</span>
                        <span class="detail-value">${new Date(data.created_at).toLocaleString()}</span>
                    </div>
                </div>
            `, 'success');
        } else {
            showMessage('viewAccountResult', `<strong>Error:</strong> ${data.error}`, 'danger');
        }
    } catch (error) {
        showMessage('viewAccountResult', `<strong>Error:</strong> Failed to fetch account. Please check if the server is running.`, 'danger');
    } finally {
        setLoading(submitButton, false);
    }
});

// List Accounts functionality
async function listAccounts() {
    const pageSize = document.getElementById('pageSize').value;
    const pageId = document.getElementById('pageId').value;
    const loadButton = document.querySelector('button[onclick="listAccounts()"]');
    
    loadButton.setAttribute('data-original-text', loadButton.textContent);
    
    clearMessage('listAccountsResult');
    setLoading(loadButton, true);
    
    try {
        const response = await fetch(`${API_BASE_URL}/accounts?page_size=${pageSize}&page_id=${pageId}`);
        const data = await response.json();
        
        if (response.ok) {
            if (data.length === 0) {
                showMessage('listAccountsResult', '<strong>No accounts found for this page.</strong>', 'info');
            } else {
                let tableHTML = `
                    <div class="table-responsive">
                        <table class="table table-striped">
                            <thead>
                                <tr>
                                    <th>ID</th>
                                    <th>Owner</th>
                                    <th>Currency</th>
                                    <th>Balance</th>
                                    <th>Created</th>
                                </tr>
                            </thead>
                            <tbody>
                `;
                
                data.forEach(account => {
                    tableHTML += `
                        <tr>
                            <td>${account.id}</td>
                            <td>${account.owner}</td>
                            <td>${account.currency}</td>
                            <td>$${account.balance}</td>
                            <td>${new Date(account.created_at).toLocaleDateString()}</td>
                        </tr>
                    `;
                });
                
                tableHTML += `
                            </tbody>
                        </table>
                    </div>
                `;
                
                document.getElementById('listAccountsResult').innerHTML = tableHTML;
            }
        } else {
            showMessage('listAccountsResult', `<strong>Error:</strong> ${data.error}`, 'danger');
        }
    } catch (error) {
        showMessage('listAccountsResult', `<strong>Error:</strong> Failed to fetch accounts. Please check if the server is running.`, 'danger');
    } finally {
        setLoading(loadButton, false);
    }
}

// Create Transfer functionality
document.getElementById('createTransferForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    
    const fromAccount = document.getElementById('fromAccount').value;
    const toAccount = document.getElementById('toAccount').value;
    const amount = document.getElementById('amount').value;
    const submitButton = e.target.querySelector('button[type="submit"]');
    
    // Validation
    if (parseInt(fromAccount) === parseInt(toAccount)) {
        showMessage('createTransferResult', '<strong>Error:</strong> From Account and To Account cannot be the same.', 'danger');
        return;
    }
    
    if (parseFloat(amount) <= 0) {
        showMessage('createTransferResult', '<strong>Error:</strong> Amount must be greater than 0.', 'danger');
        return;
    }
    
    submitButton.setAttribute('data-original-text', submitButton.textContent);
    
    clearMessage('createTransferResult');
    setLoading(submitButton, true);
    
    try {
        const response = await fetch(`${API_BASE_URL}/transfers`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                src_account: parseInt(fromAccount),
                target_account: parseInt(toAccount),
                amount: parseFloat(amount)
            })
        });
        
        const data = await response.json();
        
        if (response.ok) {
            // Expecting TransferTxResult: { FromAccount: Account, ToAccount: Account, Transfer: Transfer, ... }
            // Fallback to flat shape if backend returns a plain Transfer
            const fromAccountId = data?.FromAccount?.id ?? data?.from_account ?? '-';
            const toAccountId = data?.ToAccount?.id ?? data?.to_account ?? '-';
            const amountVal = data?.Transfer?.amount ?? data?.amount ?? '-';

            showMessage('createTransferResult', `
                <strong>Transfer Created Successfully!</strong><br>
                <div class="account-details mt-2">
                    <div class="detail-row">
                        <span class="detail-label">From Account:</span>
                        <span class="detail-value">${fromAccountId}</span>
                    </div>
                    <div class="detail-row">
                        <span class="detail-label">To Account:</span>
                        <span class="detail-value">${toAccountId}</span>
                    </div>
                    <div class="detail-row">
                        <span class="detail-label">Amount:</span>
                        <span class="detail-value">$${amountVal}</span>
                    </div>
                </div>
            `, 'success');
            
            // Clear form
            e.target.reset();
        } else {
            showMessage('createTransferResult', `<strong>Error:</strong> ${data.error}`, 'danger');
        }
    } catch (error) {
        showMessage('createTransferResult', `<strong>Error:</strong> Failed to create transfer. Please check if the server is running.`, 'danger');
    } finally {
        setLoading(submitButton, false);
    }
});

// Initialize page
document.addEventListener('DOMContentLoaded', function() {
    // Add smooth scrolling to navigation links
    document.querySelectorAll('a[href^="#"]').forEach(anchor => {
        anchor.addEventListener('click', function (e) {
            e.preventDefault();
            const target = document.querySelector(this.getAttribute('href'));
            if (target) {
                target.scrollIntoView({
                    behavior: 'smooth',
                    block: 'start'
                });
            }
        });
    });
});
