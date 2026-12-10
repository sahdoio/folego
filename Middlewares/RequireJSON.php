<?php

namespace Treino\Middlewares;


use function stripos;

use Closure;

use Bootgly\WPI\Nodes\HTTP_Server_CLI\Request;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Response;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Router\Middleware;
use Web\API\Problem;


/**
 * Write requests must be JSON — a cross-site HTML form cannot send
 * `application/json` without a CORS preflight, which this API never allows.
 */
class RequireJSON implements Middleware
{
   /**
    * @param Request $Request
    * @param Response $Response
    */
   public function process (object $Request, object $Response, Closure $Next): object
   {
      $type = (string) $Request->Header->get('Content-Type');

      // ?
      if (stripos($type, 'application/json') !== 0) {
         throw new Problem(415, detail: 'Envie o corpo como application/json.');
      }

      // :
      return $Next($Request, $Response);
   }
}
