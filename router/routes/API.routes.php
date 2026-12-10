<?php

/**
 * API routes — spec 001-user-auth (contracts/auth-api.md).
 *
 * Layers: route → Controller → Service → Repository / Security store.
 */

use Bootgly\WPI\Nodes\HTTP_Server_CLI\Request;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Response;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Router;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Router\Middlewares\RateLimit;
use Web\API\Action;
use Web\API\Problem;

use Folego\Controllers\Sessions;
use Folego\Controllers\Users;
use Folego\Middlewares\RequireJSON;
use Folego\Middlewares\Throttle;


return static function (Request $Request, Response $Response, Router $Router): Generator
{
   $JSON = new RequireJSON;

   // * Accounts — 5 registrations / 10 min per origin
   yield $Router->route('/api/users', new Action(Users::class, 'create'), POST, middlewares: [
      $JSON,
      new Throttle(new RateLimit(
         limit: 5,
         window: 600,
         key: static fn (object $Request): string => "register:{$Request->peer}"
      ))
   ]);

   // * Session — who am I / sign in (5 per minute per origin) / sign out
   yield $Router->route('/api/session', new Action(Sessions::class, 'show'), GET);
   yield $Router->route('/api/session', new Action(Sessions::class, 'create'), POST, middlewares: [
      $JSON,
      new Throttle(new RateLimit(
         limit: 5,
         window: 60,
         key: static fn (object $Request): string => "login:{$Request->peer}"
      ))
   ]);
   yield $Router->route('/api/session', new Action(Sessions::class, 'delete'), DELETE, middlewares: [$JSON]);

   // * Fallback — unknown paths are a problem+json 404
   yield $Router->route('/*', function (Request $Request, Response $Response) {
      throw new Problem(404, detail: 'Nenhuma rota corresponde a este caminho.');
   });
};
