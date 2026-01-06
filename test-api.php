<?php

/**
 * Contoh Penggunaan Go REST API dengan PHP
 * 
 * File ini mendemonstrasikan cara menggunakan API yang dibuat dengan Go
 * Pastikan server Go sudah running di http://localhost:8080
 */

// Base URL API
define('API_BASE_URL', 'http://localhost:8080/api');

/**
 * Helper function untuk hit API
 */
function callAPI($method, $url, $data = null, $isMultipart = false)
{
    $curl = curl_init();

    $options = [
        CURLOPT_URL => $url,
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_ENCODING => '',
        CURLOPT_MAXREDIRS => 10,
        CURLOPT_TIMEOUT => 30,
        CURLOPT_HTTP_VERSION => CURL_HTTP_VERSION_1_1,
        CURLOPT_CUSTOMREQUEST => $method,
    ];

    if ($data !== null) {
        if ($isMultipart) {
            // Untuk upload file
            $options[CURLOPT_POSTFIELDS] = $data;
        } else {
            // Untuk JSON
            $options[CURLOPT_POSTFIELDS] = json_encode($data);
            $options[CURLOPT_HTTPHEADER] = [
                'Content-Type: application/json',
                'Accept: application/json'
            ];
        }
    }

    curl_setopt_array($curl, $options);

    $response = curl_exec($curl);
    $err = curl_error($curl);
    $httpCode = curl_getinfo($curl, CURLINFO_HTTP_CODE);

    curl_close($curl);

    if ($err) {
        return [
            'success' => false,
            'error' => "cURL Error: " . $err,
            'http_code' => $httpCode
        ];
    }

    return [
        'success' => true,
        'data' => json_decode($response, true),
        'http_code' => $httpCode,
        'raw_response' => $response
    ];
}

/**
 * Helper untuk print response dengan format bagus
 */
function printResponse($title, $response)
{
    echo "\n========================================\n";
    echo "  $title\n";
    echo "========================================\n";
    echo "HTTP Code: " . $response['http_code'] . "\n";

    if ($response['success']) {
        echo "Response:\n";
        echo json_encode($response['data'], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES) . "\n";
    } else {
        echo "Error: " . $response['error'] . "\n";
    }
    echo "\n";
}

// ============================================
// 1. CREATE PRODUCT
// ============================================
echo "\n🚀 TESTING GO REST API\n";

$newProduct = [
    'name' => 'Laptop Gaming ASUS ROG',
    'description' => 'Laptop gaming dengan spesifikasi tinggi',
    'price' => 25000000,
    'stock' => 5
];

$response = callAPI('POST', API_BASE_URL . '/products', $newProduct);
printResponse('1. CREATE PRODUCT', $response);

// Simpan product ID untuk digunakan nanti
$productId = null;
if ($response['success'] && isset($response['data']['data']['id'])) {
    $productId = $response['data']['data']['id'];
    echo "✅ Product ID created: $productId\n\n";
}

// ============================================
// 2. GET ALL PRODUCTS
// ============================================
$response = callAPI('GET', API_BASE_URL . '/products');
printResponse('2. GET ALL PRODUCTS', $response);

// ============================================
// 3. GET PRODUCT BY ID
// ============================================
if ($productId) {
    $response = callAPI('GET', API_BASE_URL . '/products/' . $productId);
    printResponse('3. GET PRODUCT BY ID', $response);
}

// ============================================
// 4. UPDATE PRODUCT
// ============================================
if ($productId) {
    $updateData = [
        'name' => 'Laptop Gaming ASUS ROG Updated',
        'description' => 'Laptop gaming dengan spesifikasi tinggi - UPDATED',
        'price' => 27000000,
        'stock' => 3
    ];

    $response = callAPI('PUT', API_BASE_URL . '/products/' . $productId, $updateData);
    printResponse('4. UPDATE PRODUCT', $response);
}

// ============================================
// 5. SEARCH PRODUCTS
// ============================================
$response = callAPI('GET', API_BASE_URL . '/products/search?q=laptop');
printResponse('5. SEARCH PRODUCTS', $response);

// ============================================
// 6. UPLOAD IMAGE (jika ada file image)
// ============================================
if ($productId) {
    // Contoh upload - ganti path dengan file image yang ada
    $imageFile = 'test-image.jpg';

    if (file_exists($imageFile)) {
        $cfile = new CURLFile($imageFile, mime_content_type($imageFile), 'image.jpg');
        $data = ['image' => $cfile];

        $response = callAPI('POST', API_BASE_URL . '/products/' . $productId . '/upload', $data, true);
        printResponse('6. UPLOAD IMAGE', $response);
    } else {
        echo "\n========================================\n";
        echo "  6. UPLOAD IMAGE\n";
        echo "========================================\n";
        echo "⚠️  Skip upload - file test-image.jpg tidak ditemukan\n";
        echo "Buat file image dengan nama 'test-image.jpg' untuk test upload\n\n";
    }
}

// ============================================
// 7. COMPRESS ALL IMAGES
// ============================================
$response = callAPI('POST', API_BASE_URL . '/products/compress');
printResponse('7. COMPRESS ALL IMAGES', $response);

// ============================================
// 8. CREATE MORE PRODUCTS
// ============================================
$products = [
    [
        'name' => 'Mouse Gaming Logitech',
        'description' => 'Mouse gaming RGB dengan 16000 DPI',
        'price' => 500000,
        'stock' => 20
    ],
    [
        'name' => 'Keyboard Mechanical RGB',
        'description' => 'Keyboard mechanical dengan RGB lighting',
        'price' => 850000,
        'stock' => 15
    ],
    [
        'name' => 'Monitor Gaming 144Hz',
        'description' => 'Monitor gaming 27 inch 144Hz',
        'price' => 3500000,
        'stock' => 8
    ]
];

echo "\n========================================\n";
echo "  8. CREATE MULTIPLE PRODUCTS\n";
echo "========================================\n";

foreach ($products as $index => $product) {
    $response = callAPI('POST', API_BASE_URL . '/products', $product);
    if ($response['success']) {
        $id = $response['data']['data']['id'] ?? 'N/A';
        echo "✅ Product #" . ($index + 1) . " created with ID: $id - " . $product['name'] . "\n";
    } else {
        echo "❌ Failed to create product #" . ($index + 1) . "\n";
    }
}
echo "\n";

// ============================================
// 9. GET ALL PRODUCTS AGAIN
// ============================================
$response = callAPI('GET', API_BASE_URL . '/products');
printResponse('9. GET ALL PRODUCTS (After Insert)', $response);

// ============================================
// 10. DELETE PRODUCT (Optional)
// ============================================
echo "\n========================================\n";
echo "  10. DELETE PRODUCT (OPTIONAL)\n";
echo "========================================\n";
echo "Uncomment code below untuk test delete product\n\n";

/*
if ($productId) {
    $response = callAPI('DELETE', API_BASE_URL . '/products/' . $productId);
    printResponse('DELETE PRODUCT', $response);
}
*/

// ============================================
// 11. HEALTH CHECK
// ============================================
$response = callAPI('GET', 'http://localhost:8080/health');
printResponse('11. HEALTH CHECK', $response);

// ============================================
// SUMMARY
// ============================================
echo "\n========================================\n";
echo "  📊 TESTING SUMMARY\n";
echo "========================================\n";
echo "✅ Semua API endpoint sudah di-test!\n";
echo "\nEndpoints yang di-test:\n";
echo "  1. POST   /api/products           - Create product\n";
echo "  2. GET    /api/products           - Get all products\n";
echo "  3. GET    /api/products/{id}      - Get product by ID\n";
echo "  4. PUT    /api/products/{id}      - Update product\n";
echo "  5. GET    /api/products/search    - Search products\n";
echo "  6. POST   /api/products/{id}/upload - Upload image\n";
echo "  7. POST   /api/products/compress  - Compress images\n";
echo "  8. DELETE /api/products/{id}      - Delete product (commented)\n";
echo "  9. GET    /health                 - Health check\n";
echo "\n";

// ============================================
// EXAMPLE: Fungsi-fungsi Helper yang bisa digunakan
// ============================================

/**
 * Get all products
 */
function getAllProducts()
{
    return callAPI('GET', API_BASE_URL . '/products');
}

/**
 * Get product by ID
 */
function getProductById($id)
{
    return callAPI('GET', API_BASE_URL . '/products/' . $id);
}

/**
 * Create new product
 */
function createProduct($name, $description, $price, $stock)
{
    $data = [
        'name' => $name,
        'description' => $description,
        'price' => $price,
        'stock' => $stock
    ];
    return callAPI('POST', API_BASE_URL . '/products', $data);
}

/**
 * Update product
 */
function updateProduct($id, $name, $description, $price, $stock)
{
    $data = [
        'name' => $name,
        'description' => $description,
        'price' => $price,
        'stock' => $stock
    ];
    return callAPI('PUT', API_BASE_URL . '/products/' . $id, $data);
}

/**
 * Delete product
 */
function deleteProduct($id)
{
    return callAPI('DELETE', API_BASE_URL . '/products/' . $id);
}

/**
 * Search products
 */
function searchProducts($keyword)
{
    return callAPI('GET', API_BASE_URL . '/products/search?q=' . urlencode($keyword));
}

/**
 * Upload product image
 */
function uploadProductImage($productId, $imagePath)
{
    if (!file_exists($imagePath)) {
        return [
            'success' => false,
            'error' => 'File not found'
        ];
    }

    $cfile = new CURLFile($imagePath, mime_content_type($imagePath), basename($imagePath));
    $data = ['image' => $cfile];

    return callAPI('POST', API_BASE_URL . '/products/' . $productId . '/upload', $data, true);
}

/**
 * Compress all images
 */
function compressAllImages()
{
    return callAPI('POST', API_BASE_URL . '/products/compress');
}

echo "\n💡 Helper functions sudah tersedia di file ini!\n";
echo "Contoh penggunaan:\n";
echo "  - getAllProducts()\n";
echo "  - getProductById(\$id)\n";
echo "  - createProduct(\$name, \$desc, \$price, \$stock)\n";
echo "  - updateProduct(\$id, \$name, \$desc, \$price, \$stock)\n";
echo "  - deleteProduct(\$id)\n";
echo "  - searchProducts(\$keyword)\n";
echo "  - uploadProductImage(\$id, \$imagePath)\n";
echo "  - compressAllImages()\n";
echo "\n";
