<?php

use Bootgly\ADI\Databases\SQL;
use Bootgly\ADI\Databases\SQL\Schema\Runner as Migrations;
use Bootgly\ADI\Databases\SQL\Seed\Runner as Seeds;
use Bootgly\API\Endpoints\Server\Modes;
use Bootgly\API\Projects\Project;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Request\Session;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Router\Middlewares\BodyParser;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Router\Middlewares\RequestId;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Router\Middlewares\SecureHeaders;
use Web\API\Problems;
use Web\App;
use Web\App\Configs;


return new Project(
   // # Project Metadata
   name: 'Folego',
   description: 'Fôlego — app para personal trainers e alunos (treinos, execução com timer, calendário)',
   version: '0.1.0',
   author: 'Fôlego',
   exportable: true,

   // # Project Boot Function
   boot: function (array $arguments = [], array $options = []): void
   {
      // @ Database — migrate + seed the SQLite file before the fork
      $file = getenv('DB_NAME') ?: __DIR__ . '/database/folego.sqlite';
      $Database = new SQL(['driver' => 'sqlite', 'database' => $file]);
      new Migrations($Database, __DIR__ . '/database/migrations', "{$file}.migrations.lock")->up();
      new Seeds($Database, __DIR__ . '/database/seeders', "{$file}.seeders.lock")->run();

      // ! Session policy — 30 days, HttpOnly, SameSite=Lax; Secure only behind HTTPS
      Session::$name = 'FOLEGOSID';
      Session::$lifetime = 60 * 60 * 24 * 30;
      Session::$cookieLifetime = 60 * 60 * 24 * 30;
      Session::$secure = getenv('APP_HTTPS') === '1';

      $App = new App(Mode: match (true) {
         isset($options['f']) => Modes::Foreground,
         isset($options['i']) => Modes::Interactive,
         isset($options['m']) => Modes::Monitor,
         default => Modes::Daemon
      });

      $App
         ->configure(new Configs(
            port: getenv('PORT') ? (int) getenv('PORT') : 8090,
            // ! Single worker — SQLite keeps writes contention-free
            workers: 1,
            // ! REST stack: no CSRF token (JSON + custom header guard in the API middleware)
            Middlewares: [
               new SecureHeaders,
               new RequestId,
               new BodyParser,
               new Problems
            ]
         ))
         ->load(__DIR__ . '/router')
         ->start();
   }
);
