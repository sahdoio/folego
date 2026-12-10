<?php

namespace Folego\Controllers;


use Bootgly\WPI\Nodes\HTTP_Server_CLI\Request;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Response;
use Folego\Services\Failures\Failure;
use Web\API\Problem;


/**
 * The signed-in session — `GET|POST|DELETE /api/session`.
 */
class Sessions extends Controller
{
   /**
    * Who is signed in on this device.
    */
   public function show (Request $Request, Response $Response): Response
   {
      $User = $this->authenticate($Response)->find($this->identify($Request));

      // ? No session, or the account is gone
      if ($User === null) {
         throw new Problem(401, detail: 'Não autenticado.');
      }

      // :
      return $this->present($Response, $User);
   }

   /**
    * Sign in with e-mail + password.
    */
   public function create (Request $Request, Response $Response): Response
   {
      // @
      try {
         $User = $this->authenticate($Response)->login(
            email: $this->read($Request, 'email'),
            password: $this->read($Request, 'password')
         );
      }
      catch (Failure $Failure) {
         throw $this->translate($Failure);
      }

      $this->enter($Request, $User);

      // :
      return $this->present($Response, $User);
   }

   /**
    * Sign out — idempotent.
    */
   public function delete (Request $Request, Response $Response): Response
   {
      $this->leave($Request);

      // : 204 No Content
      return $Response(code: 204);
   }
}
