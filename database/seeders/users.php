<?php

/**
 * Development account — demo@treino.app / treino123. Created once, never overwritten.
 */

use Bootgly\ADI\Databases\SQL;
use Bootgly\ADI\Databases\SQL\Builder\Identifier;
use Bootgly\ADI\Databases\SQL\Seed;
use Bootgly\ADI\Databases\SQL\Seed\Seeder;
use Bootgly\API\Security\Password;


return new Seeder(
   Run: function (SQL $Database, Seed $Seed) {
      $email = 'demo@treino.app';

      // ? Already there — keep it as it is
      $Operation = $Database->await($Database->query('SELECT id FROM users WHERE email = $1', [$email]));
      if ($Operation->rows !== []) {
         return null;
      }

      // :
      return $Database->table(new Identifier('users'))
         ->insert()
         ->set(new Identifier('name'), 'Conta Demo')
         ->set(new Identifier('email'), $email)
         ->set(new Identifier('password'), new Password()->hash('treino123'));
   }
);
