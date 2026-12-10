<?php

use Bootgly\ACI\Tests\Suite\Test;
use Bootgly\API\Security\Password;
use Bootgly\API\Security\Users as Credentials;
use Treino\Services\Authentication;
use Treino\Services\Failures\Unauthorized;


return new Test(
   description: 'Authentication::login / find — US2 + US3 (spec 001-user-auth)',
   test: function () {
      $Database = (include __DIR__ . '/Database.php')();
      $Auth = new Authentication($Database, new Credentials($Database, new Password(memory: 19456, time: 2)));
      $Created = $Auth->register('Bruno', 'bruno@email.com', 'segredo123', 'segredo123');

      // @ Right credentials (e-mail in another casing)
      $User = $Auth->login(' BRUNO@email.com', 'segredo123');
      yield assert(assertion: $User->id === $Created->id, description: 'login with valid credentials');

      // @ Wrong password and unknown e-mail — the same failure, the same message (FR-007)
      $messages = [];
      foreach ([['bruno@email.com', 'errada123'], ['ninguem@email.com', 'errada123']] as [$email, $password]) {
         try {
            $Auth->login($email, $password);
         }
         catch (Unauthorized $Unauthorized) {
            $messages[] = $Unauthorized->getMessage();
         }
      }
      yield assert(assertion: count($messages) === 2, description: 'both bad logins rejected');
      yield assert(
         assertion: $messages[0] === $messages[1] && $messages[0] === 'E-mail ou senha inválidos.',
         description: 'uniform failure message'
      );

      // @ find — US3
      yield assert(assertion: $Auth->find($Created->id)?->email === 'bruno@email.com', description: 'find the signed-in account');
      yield assert(assertion: $Auth->find(0) === null, description: 'no identity → null');
      yield assert(assertion: $Auth->find(9999) === null, description: 'removed account → null');
   }
);
