<?php

return [
    'paths' => ['api/*'],
    'allowed_origins' => [env('FRONTEND_URL', 'https://app.example.com')],
    'allowed_methods' => ['*'],
    'supports_credentials' => false,
];
