<?php

/**
 * Test fixture — a fresh in-memory database with every migration applied.
 * Returns a closure: `$Database = (include __DIR__ . '/Database.php')();`
 */

use Bootgly\ADI\Databases\SQL;
use Bootgly\ADI\Databases\SQL\Schema\Runner as Migrations;


return static function (): SQL {
   $Database = new SQL(['driver' => 'sqlite', 'database' => ':memory:']);
   $lock = sys_get_temp_dir() . '/treino-tests.' . bin2hex(random_bytes(6)) . '.lock';

   try {
      new Migrations($Database, __DIR__ . '/../../database/migrations', $lock)->up();
   }
   finally {
      foreach ([$lock, "{$lock}.guard"] as $file) {
         if (is_file($file) === true) {
            unlink($file);
         }
      }
   }

   return $Database;
};
