<?php

namespace Treino\Controllers;


use Bootgly\WPI\Nodes\HTTP_Server_CLI\Request;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Response;
use Treino\Services\Failures\Failure;


/**
 * Accounts — `POST /api/users` creates one and signs it in.
 */
class Users extends Controller
{
   public function create (Request $Request, Response $Response): Response
   {
      // @
      try {
         $User = $this->authenticate($Response)->register(
            name: $this->read($Request, 'name'),
            email: $this->read($Request, 'email'),
            password: $this->read($Request, 'password'),
            confirmation: $this->read($Request, 'password_confirmation')
         );
      }
      catch (Failure $Failure) {
         throw $this->translate($Failure);
      }

      $this->enter($Request, $User);

      // : 201 Created
      return $this->present($Response, $User, 201);
   }
}
