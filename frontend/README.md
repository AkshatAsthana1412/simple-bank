# Simple Bank Frontend

A modern, responsive web frontend for the Simple Bank API built with HTML, CSS, JavaScript, and Bootstrap.

## Features

- **Create Account**: Create new bank accounts with owner name and currency (USD/EUR)
- **View Account**: Retrieve account details by ID
- **List Accounts**: Browse accounts with pagination support
- **Create Transfer**: Transfer money between accounts

## Setup Instructions

### Prerequisites

1. **Simple Bank Backend**: Ensure the Simple Bank Go server is running on `http://localhost:8080`
2. **Web Server**: You need a web server to serve the frontend files (due to CORS restrictions)

### Running the Frontend

```bash
make frontend
```

Then open `http://localhost:8000` in your browser.


#### Option 3: Using Live Server (VS Code Extension)
1. Install the "Live Server" extension in VS Code
2. Right-click on `index.html` and select "Open with Live Server"

### Backend Setup

Make sure your Simple Bank backend is running:

```bash
make server
```

The backend should be accessible at `http://localhost:8080`.

## Usage

### Create Account
1. Navigate to the "Create Account" section
2. Enter the owner's name
3. Select currency (USD or EUR)
4. Click "Create Account"
5. View the created account details

### View Account
1. Navigate to the "View Account Details" section
2. Enter the account ID
3. Click "View Account"
4. See the account information displayed

### List Accounts
1. Navigate to the "List Accounts" section
2. Select page size (5-10 accounts per page)
3. Enter page number
4. Click "Load Accounts"
5. View accounts in a table format

### Create Transfer
1. Navigate to the "Create Transfer" section
2. Enter source account ID
3. Enter destination account ID
4. Enter transfer amount
5. Click "Create Transfer"
6. View transfer confirmation

## API Endpoints

The frontend communicates with these backend endpoints:

- `POST /accounts` - Create new account
- `GET /accounts/:id` - Get account by ID
- `GET /accounts?page_size=X&page_id=Y` - List accounts with pagination
- `POST /transfers` - Create money transfer

## Troubleshooting

### CORS Issues
If you encounter CORS errors, ensure you're serving the frontend through a web server (not opening the HTML file directly in the browser).

### Backend Connection Issues
- Verify the backend is running on `http://localhost:8080`
- Check browser console for network errors
- Ensure no firewall is blocking the connection

### Validation Errors
- Account IDs must be positive integers
- Transfer amounts must be greater than 0
- Source and destination accounts must be different
- Currency must be either USD or EUR

## File Structure

```
frontend/
├── index.html          # Main HTML file
├── css/
│   └── styles.css     # Custom CSS styles
├── js/
│   └── app.js         # JavaScript application logic
└── README.md          # This file
```

## Browser Compatibility

- Chrome 60+
- Firefox 55+
- Safari 12+
- Edge 79+

## Technologies Used

- **HTML5**: Semantic markup
- **CSS3**: Custom styling and responsive design
- **JavaScript (ES6+)**: Modern JavaScript with Fetch API
- **Bootstrap 5**: UI framework for responsive design
- **Fetch API**: HTTP requests to backend
