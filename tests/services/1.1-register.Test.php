<?php

use Bootgly\ACI\Tests\Suite\Test;
use Bootgly\API\Security\Password;
use Bootgly\API\Security\Users as Credentials;
use Folego\Services\Authentication;
use Folego\Services\Failures\Duplicate;
use Folego\Services\Failures\Invalid;


return new Test(
   description: 'Authentication::register — US1 (spec 001-user-auth)',
   test: function () {
      $Database = (include __DIR__ . '/Database.php')();
      // ! Lowest policy the framework allows (OWASP floor) — keeps the suite fast
      $Auth = new Authentication($Database, new Credentials($Database, new Password(memory: 19456, time: 2)));

      // @ Valid registration — e-mail normalized, password never exposed
      $User = $Auth->register('  Ana  ', ' Ana@Email.com ', 'segredo123', 'segredo123');
      yield assert(assertion: $User->id > 0, description: 'account created with an id');
      yield assert(assertion: $User->name === 'Ana', description: 'name trimmed');
      yield assert(assertion: $User->email === 'ana@email.com', description: 'e-mail trimmed + lowercase (FR-003)');

      $row = $Database->await($Database->query('SELECT password FROM users WHERE id = $1', [$User->id]))->rows[0];
      yield assert(
         assertion: str_starts_with($row['password'], '$argon2id$'),
         description: 'password stored only as an argon2id hash (FR-005)'
      );

      // @ Duplicate e-mail (any casing)
      $duplicate = false;
      try {
         $Auth->register('Ana 2', 'ANA@email.com', 'segredo123', 'segredo123');
      }
      catch (Duplicate) {
         $duplicate = true;
      }
      yield assert(assertion: $duplicate, description: 'duplicate e-mail refused (FR-004)');

      // @ Validation — one message per broken field
      $errors = [];
      try {
         $Auth->register('', 'not-an-email', '123', '456');
      }
      catch (Invalid $Invalid) {
         $errors = $Invalid->errors;
      }
      yield assert(assertion: isset($errors['name']), description: 'empty name rejected');
      yield assert(assertion: isset($errors['email']), description: 'malformed e-mail rejected');
      yield assert(assertion: isset($errors['password']), description: 'short / unconfirmed password rejected (FR-002)');
   }
);
