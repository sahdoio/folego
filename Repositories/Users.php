<?php

namespace Folego\Repositories;


use RuntimeException;

use Bootgly\ADI\Databases\SQL;
use Bootgly\ADI\Databases\SQL\Operation;
use Folego\Models\User;


/**
 * Persistence of the user profile — the only layer that writes SQL for `users`.
 *
 * Credentials (enroll / verify) belong to the framework store `Security\Users`.
 */
class Users
{
   // * Config
   public private(set) SQL $Database;


   public function __construct (SQL $Database)
   {
      // * Config
      $this->Database = $Database;
   }

   /**
    * Find an account by its id — null when it does not exist.
    */
   public function find (int $id): null|User
   {
      $Operation = $this->run(
         'SELECT id, name, email, created_at FROM users WHERE id = $1 LIMIT 1',
         [$id]
      );
      $row = $Operation->rows[0] ?? null;

      // ?
      if ($row === null) {
         return null;
      }

      // :
      return new User(
         id: (int) $row['id'],
         name: (string) $row['name'],
         email: (string) $row['email'],
         createdAt: (string) $row['created_at']
      );
   }

   /**
    * Set the display name of an account.
    */
   public function name (int $id, string $name): void
   {
      $this->run('UPDATE users SET name = $1 WHERE id = $2', [$name, $id]);
   }

   // ---

   /**
    * Run one statement to completion — database failures surface as exceptions.
    *
    * @param array<int,mixed> $parameters
    */
   private function run (string $SQL, array $parameters = []): Operation
   {
      $Operation = $this->Database->await($this->Database->query($SQL, $parameters));

      // ?
      if ($Operation->error !== null) {
         throw new RuntimeException("Database failure: {$Operation->error}");
      }

      // :
      return $Operation;
   }
}
