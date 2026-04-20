<?php

namespace Backlink;

final class Info
{
    public const VERSION = '0.1.0';
    public const WEBSITE = 'https://www.trellis3.com';

    public static function getInfo(): array
    {
        return [
            'name' => 'trellis3_com',
            'version' => self::VERSION,
            'website' => self::WEBSITE,
            'description' => 'Metadata package for https://www.trellis3.com.',
        ];
    }

    public static function getPlatformUrl(): string
    {
        return self::WEBSITE;
    }
}
