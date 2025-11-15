# i18n-backend-demo

A simple and clean Golang localisation API that serves translation JSON files to frontend applications.

## Project Purpose

This backend API provides internationalization (i18n) support by serving translation files in JSON format. When a frontend application selects a language from a dropdown, it can fetch the corresponding translations via a simple HTTP GET request.

## Features

- RESTful API endpoint for fetching translations
- Support for multiple languages (English, Tamil, Hindi)
- Automatic fallback to English if requested language file is missing
- Clean, production-ready code structure
- Standard Go `net/http` package (no external dependencies)

## Project Structure

```
i18n-backend-demo/
│── main.go
│── handlers/
│     └── translations.go
│── locales/
│     ├── en.json
│     ├── ta.json
│     └── hi.json
│── go.mod
│── README.md
```

## How to Run

1. **Install Go** (if not already installed)
   - Download from [https://go.dev/dl/](https://go.dev/dl/)

2. **Navigate to project directory**
   ```bash
   cd i18n-backend-demo
   ```

3. **Run the server**
   ```bash
   go run main.go
   ```

   The server will start on `http://localhost:8080`

4. **Test the API**
   - Open your browser or use curl:
   ```bash
   curl http://localhost:8080/translations/en
   curl http://localhost:8080/translations/ta
   curl http://localhost:8080/translations/hi
   ```

## API Usage

### Endpoint

```
GET /translations/{lang}
```

### Available Languages

- `en` - English
- `ta` - Tamil
- `hi` - Hindi

### Example Requests

**Get English translations:**
```bash
GET http://localhost:8080/translations/en
```

**Response:**
```json
{
  "welcome": "Welcome",
  "login": "Login",
  "logout": "Logout",
  "dashboard": "Dashboard"
}
```

**Get Tamil translations:**
```bash
GET http://localhost:8080/translations/ta
```

**Response:**
```json
{
  "welcome": "வரவேற்பு",
  "login": "உள்நுழை",
  "logout": "வெளியேறு",
  "dashboard": "டாஷ்போர்டு"
}
```

**Get Hindi translations:**
```bash
GET http://localhost:8080/translations/hi
```

**Response:**
```json
{
  "welcome": "स्वागत है",
  "login": "लॉगिन",
  "logout": "लॉगआउट",
  "dashboard": "डैशबोर्ड"
}
```

### Fallback Behavior

If a requested language file doesn't exist (e.g., `GET /translations/fr`), the API automatically falls back to English (`en.json`) and returns those translations.

## Frontend Integration

### Using a Language Dropdown

Here's how a frontend application would typically use this API:

**JavaScript/TypeScript Example:**
```javascript
// Language dropdown change handler
async function handleLanguageChange(selectedLang) {
  try {
    const response = await fetch(`http://localhost:8080/translations/${selectedLang}`);
    const translations = await response.json();
    
    // Update your app's translation state
    updateTranslations(translations);
  } catch (error) {
    console.error('Failed to load translations:', error);
  }
}

// Example usage
document.getElementById('language-select').addEventListener('change', (e) => {
  handleLanguageChange(e.target.value); // e.g., 'en', 'ta', 'hi'
});
```

**React Example:**
```jsx
const [translations, setTranslations] = useState({});

useEffect(() => {
  const loadTranslations = async (lang) => {
    const response = await fetch(`http://localhost:8080/translations/${lang}`);
    const data = await response.json();
    setTranslations(data);
  };
  
  loadTranslations('en'); // Default language
}, []);

const handleLanguageChange = async (lang) => {
  const response = await fetch(`http://localhost:8080/translations/${lang}`);
  const data = await response.json();
  setTranslations(data);
};

// In your component
<select onChange={(e) => handleLanguageChange(e.target.value)}>
  <option value="en">English</option>
  <option value="ta">Tamil</option>
  <option value="hi">Hindi</option>
</select>
```

## Adding New Languages

To add support for a new language:

1. Create a new JSON file in the `locales/` folder (e.g., `locales/fr.json`)
2. Add translations following the same key structure as existing files
3. The API will automatically serve the new language via `GET /translations/fr`

## Error Handling

- **400 Bad Request**: Language parameter is missing
- **404 Not Found**: Translation file not found (and English fallback also missing)
- **500 Internal Server Error**: Error reading file or invalid JSON format

## License

This is a demo project for educational purposes.

