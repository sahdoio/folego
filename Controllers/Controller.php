<?php

namespace Folego\Controllers;


use function is_numeric;
use function is_string;

use Bootgly\WPI\Nodes\HTTP_Server_CLI\Request;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Response;
use Folego\Models\User;
use Folego\Resources\Users as Resource;
use Folego\Services\Authentication;
use Folego\Services\Failures\Duplicate;
use Folego\Services\Failures\Failure;
use Folego\Services\Failures\Invalid;
use Folego\Services\Failures\Unauthorized;
use Web\API\Problem;
use Web\App\Controller as Base;


/**
 * HTTP layer base — session handling and domain-failure translation.
 * Controllers never hold business rules: they call a Service.
 */
abstract class Controller extends Base
{
   /**
    * The authentication service over this request's database.
    */
   protected function authenticate (Response $Response): Authentication
   {
      // :
      return new Authentication($Response->Database->Database);
   }

   /**
    * A string body field — anything else (missing, array, number) reads as ''.
    */
   protected function read (Request $Request, string $name): string
   {
      $value = $Request->fields[$name] ?? '';

      // :
      return is_string($value) ? $value : '';
   }

   /**
    * Sign the user in on this device — fresh session id (fixation defense).
    */
   protected function enter (Request $Request, User $User): void
   {
      $Request->Session->regenerate();
      $Request->Session->set('identity', (string) $User->id);
   }

   /**
    * Sign out this device — wipe the session and rotate its id.
    */
   protected function leave (Request $Request): void
   {
      $Request->Session->flush();
      $Request->Session->regenerate();
   }

   /**
    * The account id stored in the session — 0 when nobody is signed in.
    */
   protected function identify (Request $Request): int
   {
      $identity = $Request->Session->get('identity');

      // :
      return is_numeric($identity) ? (int) $identity : 0;
   }

   /**
    * JSON envelope of one user.
    */
   protected function present (Response $Response, User $User, int $code = 200): Response
   {
      $Response->code($code);

      // :
      return $Response->JSON->send(['user' => new Resource()->transform($User)]);
   }

   /**
    * Domain failure → problem+json.
    */
   protected function translate (Failure $Failure): Problem
   {
      // :
      return match (true) {
         $Failure instanceof Invalid => new Problem(422, detail: 'Verifique os campos informados.', extensions: [
            'errors' => $Failure->errors
         ]),
         $Failure instanceof Duplicate => new Problem(409, detail: $Failure->getMessage()),
         $Failure instanceof Unauthorized => new Problem(401, detail: $Failure->getMessage()),
         default => new Problem(400, detail: $Failure->getMessage())
      };
   }
}
