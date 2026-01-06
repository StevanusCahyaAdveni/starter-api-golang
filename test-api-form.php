<?php

/**
 * Contoh Sederhana: Form HTML + PHP untuk Hit API
 * 
 * Buka file ini di browser untuk test API dengan tampilan HTML
 */

// Base URL API
define('API_BASE_URL', 'http://localhost:8080/api');

// Helper function untuk hit API
function callAPI($method, $url, $data = null)
{
    $curl = curl_init();

    $options = [
        CURLOPT_URL => $url,
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CUSTOMREQUEST => $method,
    ];

    if ($data !== null) {
        $options[CURLOPT_POSTFIELDS] = json_encode($data);
        $options[CURLOPT_HTTPHEADER] = [
            'Content-Type: application/json',
            'Accept: application/json'
        ];
    }

    curl_setopt_array($curl, $options);
    $response = curl_exec($curl);
    $httpCode = curl_getinfo($curl, CURLINFO_HTTP_CODE);
    curl_close($curl);

    return [
        'data' => json_decode($response, true),
        'http_code' => $httpCode
    ];
}

// Handle form submission
$result = null;
$action = $_POST['action'] ?? $_GET['action'] ?? null;

if ($action === 'get_all') {
    $result = callAPI('GET', API_BASE_URL . '/products');
} else if ($action === 'create' && $_SERVER['REQUEST_METHOD'] === 'POST') {
    $data = [
        'name' => $_POST['name'],
        'description' => $_POST['description'],
        'price' => (float)$_POST['price'],
        'stock' => (int)$_POST['stock']
    ];
    $result = callAPI('POST', API_BASE_URL . '/products', $data);
} else if ($action === 'get_by_id' && isset($_POST['id'])) {
    $result = callAPI('GET', API_BASE_URL . '/products/' . $_POST['id']);
} else if ($action === 'search' && isset($_POST['keyword'])) {
    $result = callAPI('GET', API_BASE_URL . '/products/search?q=' . urlencode($_POST['keyword']));
}

?>
<!DOCTYPE html>
<html lang="id">

<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Test Go REST API - PHP</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 20px;
            min-height: 100vh;
        }

        .container {
            max-width: 1200px;
            margin: 0 auto;
        }

        h1 {
            color: white;
            text-align: center;
            margin-bottom: 30px;
            text-shadow: 2px 2px 4px rgba(0, 0, 0, 0.2);
        }

        .card {
            background: white;
            border-radius: 10px;
            padding: 25px;
            margin-bottom: 20px;
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
        }

        .card h2 {
            color: #667eea;
            margin-bottom: 20px;
            border-bottom: 2px solid #667eea;
            padding-bottom: 10px;
        }

        .form-group {
            margin-bottom: 15px;
        }

        label {
            display: block;
            margin-bottom: 5px;
            font-weight: 600;
            color: #333;
        }

        input[type="text"],
        input[type="number"],
        textarea {
            width: 100%;
            padding: 10px;
            border: 2px solid #ddd;
            border-radius: 5px;
            font-size: 14px;
            transition: border-color 0.3s;
        }

        input:focus,
        textarea:focus {
            outline: none;
            border-color: #667eea;
        }

        textarea {
            resize: vertical;
            min-height: 80px;
        }

        button {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 12px 30px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 16px;
            font-weight: 600;
            transition: transform 0.2s;
        }

        button:hover {
            transform: translateY(-2px);
            box-shadow: 0 5px 15px rgba(102, 126, 234, 0.4);
        }

        .result {
            background: #f8f9fa;
            border-left: 4px solid #667eea;
            padding: 20px;
            border-radius: 5px;
            margin-top: 20px;
        }

        .result h3 {
            color: #667eea;
            margin-bottom: 10px;
        }

        .http-code {
            display: inline-block;
            padding: 5px 15px;
            border-radius: 20px;
            font-weight: 600;
            margin-bottom: 10px;
        }

        .http-200 {
            background: #d4edda;
            color: #155724;
        }

        .http-201 {
            background: #d1ecf1;
            color: #0c5460;
        }

        .http-400 {
            background: #fff3cd;
            color: #856404;
        }

        .http-404 {
            background: #f8d7da;
            color: #721c24;
        }

        .http-500 {
            background: #f8d7da;
            color: #721c24;
        }

        pre {
            background: #2d3748;
            color: #68d391;
            padding: 15px;
            border-radius: 5px;
            overflow-x: auto;
            font-size: 13px;
        }

        .grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
            gap: 20px;
        }

        .endpoint-list {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 5px;
            margin-top: 15px;
        }

        .endpoint-list ul {
            list-style: none;
            padding: 0;
        }

        .endpoint-list li {
            padding: 8px 0;
            border-bottom: 1px solid #ddd;
        }

        .endpoint-list li:last-child {
            border-bottom: none;
        }

        .method {
            display: inline-block;
            padding: 2px 8px;
            border-radius: 3px;
            font-weight: 600;
            font-size: 12px;
            margin-right: 10px;
        }

        .method-get {
            background: #61affe;
            color: white;
        }

        .method-post {
            background: #49cc90;
            color: white;
        }

        .method-put {
            background: #fca130;
            color: white;
        }

        .method-delete {
            background: #f93e3e;
            color: white;
        }
    </style>
</head>

<body>
    <div class="container">
        <h1>🚀 Test Go REST API dengan PHP</h1>

        <div class="card">
            <h2>📋 API Endpoints</h2>
            <div class="endpoint-list">
                <ul>
                    <li><span class="method method-get">GET</span> /api/products - Get all products</li>
                    <li><span class="method method-get">GET</span> /api/products/{id} - Get product by ID</li>
                    <li><span class="method method-post">POST</span> /api/products - Create product</li>
                    <li><span class="method method-put">PUT</span> /api/products/{id} - Update product</li>
                    <li><span class="method method-delete">DELETE</span> /api/products/{id} - Delete product</li>
                    <li><span class="method method-get">GET</span> /api/products/search?q=keyword - Search products</li>
                </ul>
            </div>
        </div>

        <div class="grid">
            <!-- Get All Products -->
            <div class="card">
                <h2>📦 Get All Products</h2>
                <form method="post">
                    <input type="hidden" name="action" value="get_all">
                    <button type="submit">Get All Products</button>
                </form>
            </div>

            <!-- Get By ID -->
            <div class="card">
                <h2>🔍 Get Product by ID</h2>
                <form method="post">
                    <input type="hidden" name="action" value="get_by_id">
                    <div class="form-group">
                        <label>Product ID:</label>
                        <input type="number" name="id" required placeholder="Masukkan ID">
                    </div>
                    <button type="submit">Get Product</button>
                </form>
            </div>

            <!-- Search -->
            <div class="card">
                <h2>🔎 Search Products</h2>
                <form method="post">
                    <input type="hidden" name="action" value="search">
                    <div class="form-group">
                        <label>Keyword:</label>
                        <input type="text" name="keyword" required placeholder="Cari product...">
                    </div>
                    <button type="submit">Search</button>
                </form>
            </div>
        </div>

        <!-- Create Product -->
        <div class="card">
            <h2>➕ Create New Product</h2>
            <form method="post">
                <input type="hidden" name="action" value="create">
                <div class="grid">
                    <div class="form-group">
                        <label>Product Name:</label>
                        <input type="text" name="name" required placeholder="Nama product">
                    </div>
                    <div class="form-group">
                        <label>Price:</label>
                        <input type="number" name="price" required placeholder="Harga" step="0.01">
                    </div>
                </div>
                <div class="form-group">
                    <label>Description:</label>
                    <textarea name="description" required placeholder="Deskripsi product"></textarea>
                </div>
                <div class="form-group">
                    <label>Stock:</label>
                    <input type="number" name="stock" required placeholder="Jumlah stok">
                </div>
                <button type="submit">Create Product</button>
            </form>
        </div>

        <!-- Result -->
        <?php if ($result): ?>
            <div class="card">
                <h2>📊 API Response</h2>
                <div class="result">
                    <h3>Response:</h3>
                    <span class="http-code http-<?php echo $result['http_code']; ?>">
                        HTTP <?php echo $result['http_code']; ?>
                    </span>
                    <pre><?php echo json_encode($result['data'], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES); ?></pre>
                </div>
            </div>
        <?php endif; ?>

        <div class="card">
            <h2>💡 Cara Menggunakan</h2>
            <ol style="line-height: 2; color: #555;">
                <li>Pastikan server Go sudah running di <strong>http://localhost:8080</strong></li>
                <li>Buka file ini di browser dengan PHP server (xampp/laragon/php -S)</li>
                <li>Gunakan form di atas untuk test API endpoints</li>
                <li>Response akan muncul di bagian bawah form</li>
            </ol>

            <h3 style="margin-top: 20px; color: #667eea;">Menjalankan file PHP:</h3>
            <pre style="background: #2d3748; color: #68d391; padding: 15px; border-radius: 5px;">
# Via PHP Built-in Server
php -S localhost:8000

# Atau buka di XAMPP/Laragon
# Akses: http://localhost/test-api-form.php
            </pre>
        </div>
    </div>
</body>

</html>