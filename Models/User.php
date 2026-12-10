<?php

namespace Treino\Models;


/**
 * A user account — read-only, never carries the password.
 */
final class User
{
   // * Data
   public readonly int $id;
   public readonly string $name;
   public readonly string $email;
   public readonly string $createdAt;


   public function __construct (int $id, string $name, string $email, string $createdAt)
   {
      // * Data
      $this->id = $id;
      $this->name = $name;
      $this->email = $email;
      $this->createdAt = $createdAt;
   }
}
