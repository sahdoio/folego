<?php

namespace Treino\Resources;


use Treino\Models\User;
use Web\API\Resource;


/**
 * Public JSON shape of a user — never the password.
 */
class Users extends Resource
{
   /**
    * @param User|array<string,mixed> $Entity
    *
    * @return array<string,mixed>
    */
   public function transform (object|array $Entity): array
   {
      // : Accepts the entity or an already-shaped row
      if ($Entity instanceof User) {
         return [
            'id' => $Entity->id,
            'name' => $Entity->name,
            'email' => $Entity->email,
            'created_at' => $Entity->createdAt
         ];
      }

      return [
         'id' => (int) ($Entity['id'] ?? 0),
         'name' => (string) ($Entity['name'] ?? ''),
         'email' => (string) ($Entity['email'] ?? ''),
         'created_at' => (string) ($Entity['created_at'] ?? '')
      ];
   }
}
